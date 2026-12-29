package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
)

// WindowHeight is the height of the client window.
const WindowHeight = 600

// WindowWidth is the width of the client window.
const WindowWidth = 480

const (
	menuOptionX      = 100
	menuOptionWidth  = 280
	menuOptionHeight = 55
	menuComputerY    = 125
	menuOnlineY      = 195
)

// MenuOptionAt returns 1 for the computer option, 2 for the Online option,
// and 0 when x and y are outside both menu buttons.
func MenuOptionAt(x, y int) int {
	if x >= menuOptionX && x < menuOptionX+menuOptionWidth {
		if y >= menuComputerY && y < menuComputerY+menuOptionHeight {
			return 1
		}
		if y >= menuOnlineY && y < menuOnlineY+menuOptionHeight {
			return 2
		}
	}
	return 0
}

// BoardOffsetX and BoardOffsetY reserve coordinate margins around the board.
const (
	BoardOffsetX = 30
	BoardOffsetY = 30
)

// State identifies the phases that the renderer can display.
type State int

// Renderer state values correspond to the client-facing game phases.
const (
	StateMenu State = iota
	StateOnlineWaiting
	StateOnlineError
	StateOnlineDisconnected
	StateGame
	StateGameOver
)

// RenderState contains the game information needed to draw one frame.
type RenderState struct {
	State         State  // State is the current phase of the game.
	Playing       string // Playing is the symbol of the player whose turn is active.
	PointsO       int    // PointsO is O's score.
	PointsX       int    // PointsX is X's score.
	Win           string // Win is the winner name or an empty string.
	Status        string // Status contains an optional Online status or error message.
	GuestURL      string // GuestURL is the shareable browser URL for the guest.
	OnlineEnabled bool   // OnlineEnabled indicates whether Online turn colors apply.
	BotEnabled    bool   // BotEnabled indicates whether bot turn colors apply.
	LocalTurn     bool   // LocalTurn indicates that the local human player can act.
	Action        string // Action is the current Try or Guess action.
}

// OnlineCopyButtonAt returns whether x and y are inside the guest-link copy button.
func OnlineCopyButtonAt(x, y int) bool {
	return x >= 100 && x < 380 && y >= 350 && y < 395
}

// wrapText breaks text to fit within maxWidth. It is intended for strings
// such as URLs that have no whitespace where a normal word wrapper would fail.
func wrapText(face font.Face, value string, maxWidth float64) []string {
	if value == "" {
		return nil
	}

	lines := make([]string, 0)
	current := ""
	currentWidth := float64(0)
	for _, r := range value {
		advance, ok := face.GlyphAdvance(r)
		if !ok {
			continue
		}
		runeWidth := float64(advance) / 64
		if current != "" && currentWidth+runeWidth > maxWidth {
			lines = append(lines, current)
			current = ""
			currentWidth = 0
		}
		current += string(r)
		currentWidth += runeWidth
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func textWidth(face font.Face, value string) float64 {
	width := float64(0)
	for _, r := range value {
		advance, ok := face.GlyphAdvance(r)
		if ok {
			width += float64(advance) / 64
		}
	}
	return width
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
		mx, my := ebiten.CursorPosition()
		hovered := MenuOptionAt(mx, my)
		computerColor := color.RGBA{R: 55, G: 55, B: 55, A: 255}
		onlineColor := color.RGBA{R: 55, G: 55, B: 55, A: 255}
		if hovered == 1 {
			computerColor = color.RGBA{R: 148, G: 123, B: 86, A: 255}
		}
		if hovered == 2 {
			onlineColor = color.RGBA{R: 148, G: 123, B: 86, A: 255}
		}
		vector.FillRect(screen, menuOptionX, menuComputerY, menuOptionWidth, menuOptionHeight, computerColor, false)
		vector.FillRect(screen, menuOptionX, menuOnlineY, menuOptionWidth, menuOptionHeight, onlineColor, false)

		op1 := &text.DrawOptions{}
		op1.GeoM.Translate(115, 143)
		text.Draw(screen, "1 - Play vs Computer", text.NewGoXFace(assets.NormalText), op1)

		op2 := &text.DrawOptions{}
		op2.GeoM.Translate(115, 213)
		text.Draw(screen, "2 - Play vs Online Player", text.NewGoXFace(assets.NormalText), op2)
		return
	}

	if state.State == StateOnlineWaiting {
		op := &text.DrawOptions{}
		op.GeoM.Translate(100, 150)
		text.Draw(screen, "Session open!", text.NewGoXFace(assets.NormalText), op)

		opWaiting := &text.DrawOptions{}
		opWaiting.GeoM.Translate(100, 220)
		text.Draw(screen, "Waiting for another player...", text.NewGoXFace(assets.NormalText), opWaiting)
		if state.GuestURL != "" {
			lines := wrapText(assets.NormalText, state.GuestURL, 280)
			const maxURLLines = 5
			if len(lines) > maxURLLines {
				lines = lines[:maxURLLines]
				last := []rune(lines[maxURLLines-1])
				for len(last) > 0 && textWidth(assets.NormalText, string(last)+"...") > 280 {
					last = last[:len(last)-1]
				}
				lines[maxURLLines-1] = string(last) + "..."
			}
			lineSpacing := float64(assets.NormalText.Metrics().Height) / 64
			for i, line := range lines {
				opURL := &text.DrawOptions{
					LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter},
				}
				opURL.GeoM.Translate(float64(WindowWidth)/2, 250+float64(i)*lineSpacing)
				opURL.ColorScale.ScaleWithColor(color.White)
				text.Draw(screen, line, text.NewGoXFace(assets.NormalText), opURL)
			}
		}
		copyColor := color.RGBA{R: 77, G: 73, B: 80, A: 255}
		mx, my := ebiten.CursorPosition()
		if OnlineCopyButtonAt(mx, my) {
			copyColor = color.RGBA{R: 148, G: 123, B: 86, A: 255}
		}
		vector.FillRect(screen, 100, 350, 280, 45, copyColor, false)
		opCopy := &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter},
		}
		opCopy.GeoM.Translate(240, 362)
		opCopy.ColorScale.ScaleWithColor(color.White)
		text.Draw(screen, "Copy guest link", text.NewGoXFace(assets.NormalText), opCopy)
		return
	}

	if state.State == StateOnlineError || state.State == StateOnlineDisconnected {
		op := &text.DrawOptions{}
		op.GeoM.Translate(100, 150)
		title := "Online connection error"
		if state.State == StateOnlineDisconnected {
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
	board := assets.Board
	if (state.OnlineEnabled || state.BotEnabled) && state.State == StateGame {
		if state.LocalTurn {
			board = assets.ActiveBoard
		} else {
			board = assets.InactiveBoard
		}
	}
	boardOp := &ebiten.DrawImageOptions{}
	boardOp.GeoM.Translate(BoardOffsetX, BoardOffsetY)
	screen.DrawImage(board, boardOp)

	gameOp := &ebiten.DrawImageOptions{}
	gameOp.GeoM.Translate(BoardOffsetX, BoardOffsetY)
	screen.DrawImage(gameImage, gameOp)

	if state.State == StateGame || state.State == StateGameOver {
		face := text.NewGoXFace(assets.NormalText)
		columnCenters := []float64{
			BoardOffsetX + BoardSize/6,
			BoardOffsetX + BoardSize/2,
			BoardOffsetX + BoardSize*5/6,
		}
		for i, coordinate := range []string{"1", "2", "3"} {
			op := &text.DrawOptions{
				LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter},
			}
			op.GeoM.Translate(columnCenters[i], 18)
			op.ColorScale.ScaleWithColor(color.White)
			text.Draw(screen, coordinate, face, op)
		}

		rowCenters := []float64{
			BoardOffsetY + BoardSize/6,
			BoardOffsetY + BoardSize/2,
			BoardOffsetY + BoardSize*5/6,
		}
		for i, coordinate := range []string{"A", "B", "C"} {
			op := &text.DrawOptions{
				LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter},
			}
			op.GeoM.Translate(12, rowCenters[i])
			op.ColorScale.ScaleWithColor(color.White)
			text.Draw(screen, coordinate, face, op)
		}
	}

	if state.State == StateGame && state.Action != "" {
		action := state.Action
		if state.OnlineEnabled && !state.LocalTurn {
			action = "Opponent's turn"
		}
		actionOp := &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter},
		}
		actionOp.GeoM.Translate(float64(BoardOffsetX)+float64(BoardSize)/2, float64(BoardOffsetY+BoardSize)+20)
		actionOp.ColorScale.ScaleWithColor(color.White)
		text.Draw(screen, action, text.NewGoXFace(assets.NormalText), actionOp)
	}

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
	scoreSegments := []struct {
		text  string
		color color.Color
	}{
		{text: "Rounds won: ", color: color.White},
		{text: "O", color: color.RGBA{R: 210, G: 211, B: 38, A: 255}},
		{text: fmt.Sprintf(": %v | ", state.PointsO), color: color.White},
		{text: "X", color: color.RGBA{R: 100, G: 92, B: 245, A: 255}},
		{text: fmt.Sprintf(": %v", state.PointsX), color: color.White},
	}
	scoreWidth := 0.0
	for _, segment := range scoreSegments {
		scoreWidth += float64(font.MeasureString(assets.NormalText, segment.text)) / 64
	}
	scoreX := float64(WindowWidth)/2 - scoreWidth/2
	scoreY := float64(WindowHeight-5) - ascent
	scoreFace := text.NewGoXFace(assets.NormalText)
	for _, segment := range scoreSegments {
		opOX := &text.DrawOptions{}
		opOX.GeoM.Translate(scoreX, scoreY)
		opOX.ColorScale.ScaleWithColor(segment.color)
		text.Draw(screen, segment.text, scoreFace, opOX)
		scoreX += float64(font.MeasureString(assets.NormalText, segment.text)) / 64
	}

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
	op.GeoM.Translate(float64(x*CellSize+7), float64(y*CellSize+7))

	switch sym {
	case "O":
		gameImage.DrawImage(assets.Circle, op)
	case "X":
		gameImage.DrawImage(assets.Cross, op)
	}
}
