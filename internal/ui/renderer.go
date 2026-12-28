package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// WindowHeight is the height of the client window.
const WindowHeight = 600

// State identifies the phases that the renderer can display.
type State int

// Renderer state values correspond to the client-facing game phases.
const (
	StateMenu State = iota
	StateLANWaiting
	StateLANError
	StateLANDisconnected
	StateGame
	StateGameOver
)

// RenderState contains the game information needed to draw one frame.
type RenderState struct {
	State   State  // State is the current phase of the game.
	Playing string // Playing is the symbol of the player whose turn is active.
	PointsO int    // PointsO is O's score.
	PointsX int    // PointsX is X's score.
	Win     string // Win is the winner name or an empty string.
	Status  string // Status contains an optional LAN status or error message.
}

// DrawKeyProgress draws the progress message for a held key.
func DrawKeyProgress(key ebiten.Key, screen *ebiten.Image, assets *Assets) {
	if inpututil.KeyPressDuration(key) <= 1 {
		return
	}

	var msgText string
	var colorText color.RGBA
	ascent := float64(assets.NormalText.Metrics().Ascent) / 64
	colorChange := 255 - (255 / 60 * uint8(inpututil.KeyPressDuration(key)))
	switch key {
	case ebiten.KeyEscape:
		msgText = "CLOSING..."
		colorText = color.RGBA{R: 255, G: colorChange, B: colorChange, A: 255}
	case ebiten.KeyR:
		msgText = "RESETING..."
		colorText = color.RGBA{R: colorChange, G: 255, B: 255, A: 255}
	}

	op := &text.DrawOptions{}
	op.GeoM.Translate(BoardSize/2, float64(WindowHeight-30)-ascent)
	op.ColorScale.ScaleWithColor(colorText)
	text.Draw(screen, msgText, text.NewGoXFace(assets.NormalText), op)
}

// RenderGame draws the menu or the active game on screen.
func RenderGame(screen *ebiten.Image, gameImage *ebiten.Image, assets *Assets, state RenderState) {
	if state.State == StateMenu {
		op1 := &text.DrawOptions{}
		op1.GeoM.Translate(100, 150)
		text.Draw(screen, "1 - Play vs Computer", text.NewGoXFace(assets.NormalText), op1)

		op2 := &text.DrawOptions{}
		op2.GeoM.Translate(100, 220)
		text.Draw(screen, "2 - Play vs LAN Player", text.NewGoXFace(assets.NormalText), op2)
		return
	}

	if state.State == StateLANWaiting {
		op := &text.DrawOptions{}
		op.GeoM.Translate(100, 150)
		text.Draw(screen, "Session open!", text.NewGoXFace(assets.NormalText), op)

		opWaiting := &text.DrawOptions{}
		opWaiting.GeoM.Translate(100, 220)
		text.Draw(screen, "Waiting for another player...", text.NewGoXFace(assets.NormalText), opWaiting)
		return
	}

	if state.State == StateLANError || state.State == StateLANDisconnected {
		op := &text.DrawOptions{}
		op.GeoM.Translate(100, 150)
		title := "LAN connection error"
		if state.State == StateLANDisconnected {
			title = "Opponent disconnected"
		}
		text.Draw(screen, title, text.NewGoXFace(assets.NormalText), op)

		opStatus := &text.DrawOptions{}
		opStatus.GeoM.Translate(100, 220)
		text.Draw(screen, state.Status, text.NewGoXFace(assets.NormalText), opStatus)
		return
	}

	// Draw the static board first, then overlay the image that contains the
	// symbols already placed during the current round.
	screen.DrawImage(assets.Board, nil)
	screen.DrawImage(gameImage, nil)

	// The currently played symbol follows the cursor, so its text position
	// is derived from the cursor coordinates on every frame.
	mx, my := ebiten.CursorPosition()

	// Text metrics returned by golang.org/x/image/font are in 26.6 fixed-point
	// units. Divide by 64 to convert these values to pixels.
	msgFPS := fmt.Sprintf("TPS: %0.2f\nFPS: %0.2f", ebiten.ActualTPS(), ebiten.ActualTPS())
	lineSpacing := float64(assets.NormalText.Metrics().Height) / 64
	ascent := float64(assets.NormalText.Metrics().Ascent) / 64

	// Keep the performance text near the bottom-left of the window. The
	// ascent and line spacing keep its baseline and lower line inside the UI.
	opFPS := &text.DrawOptions{}
	opFPS.LineSpacing = lineSpacing
	opFPS.GeoM.Translate(0, float64(WindowHeight-30)-lineSpacing-ascent)
	opFPS.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, msgFPS, text.NewGoXFace(assets.NormalText), opFPS)

	// These messages become visible while the corresponding reset or exit key
	// is held; their exact text and color are handled by DrawKeyProgress.
	DrawKeyProgress(ebiten.KeyEscape, screen, assets)
	DrawKeyProgress(ebiten.KeyR, screen, assets)

	// Center the score text horizontally in the area reserved below the board.
	msgOX := fmt.Sprintf("O: %v | X: %v", state.PointsO, state.PointsX)
	opOX := &text.DrawOptions{}
	opOX.GeoM.Translate(BoardSize/2, float64(WindowHeight-5)-ascent)
	opOX.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, msgOX, text.NewGoXFace(assets.NormalText), opOX)

	if state.Win != "" {
		// The large text face is used only for the end-of-round message.
		msgWin := fmt.Sprintf("%v wins!", state.Win)
		opWin := &text.DrawOptions{}
		opWin.LineSpacing = float64(assets.BigText.Metrics().Height) / 64
		opWin.GeoM.Translate(70, 200-float64(assets.BigText.Metrics().Ascent)/64)
		opWin.ColorScale.ScaleWithColor(color.RGBA{G: 50, B: 200, A: 255})
		text.Draw(screen, msgWin, text.NewGoXFace(assets.BigText), opWin)
	}

	// Offset the active-symbol text vertically by the font ascent so it
	// appears beside the cursor rather than with its top hidden below it.
	opPlaying := &text.DrawOptions{}
	opPlaying.GeoM.Translate(float64(mx), float64(my)-ascent)
	opPlaying.ColorScale.ScaleWithColor(color.RGBA{G: 255, A: 255})
	text.Draw(screen, state.Playing, text.NewGoXFace(assets.NormalText), opPlaying)
}

// DrawSymbol draws sym at board coordinates x, y on gameImage.
func DrawSymbol(gameImage *ebiten.Image, assets *Assets, x, y int, sym string) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x*160+7), float64(y*160+7))

	switch sym {
	case "O":
		gameImage.DrawImage(assets.Circle, op)
	case "X":
		gameImage.DrawImage(assets.Cross, op)
	}
}
