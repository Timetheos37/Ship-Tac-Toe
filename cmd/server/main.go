package main

import (
	"GoTicTacToe/internal/bot"
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/fogleman/gg"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

const (
	sWidth      = 480
	sHeight     = 600
	fontSize    = 15
	bigFontSize = 100
	dpi         = 72
	StateMenu   = iota
	StateGame
	StateGameOver
)

var (
	normalText  font.Face
	bigText     font.Face
	boardImage  *ebiten.Image
	symbolImage *ebiten.Image
	circleImage *ebiten.Image
	crossImage  *ebiten.Image
	textImage   = ebiten.NewImage(sWidth, sWidth)
	gameImage   = ebiten.NewImage(sWidth, sWidth)
)
var ai = bot.New()

type Game struct {
	playing      string
	state        int
	gameBoard    [3][3]string
	round        int
	pointsO      int
	pointsX      int
	win          string
	alter        int
	botEnabled   bool
	botSymbol    string
	playerSymbol string
}

type Grid struct {
	Size      float64
	LineWidth float64
	Color     color.Color
}

func (g *Grid) BuildGrid() *ebiten.Image {
	dc := gg.NewContext(int(g.Size), int(g.Size))
	dc.SetColor(g.Color)
	dc.SetLineWidth(g.LineWidth)
	dc.SetLineCapRound()

	cellSize := g.Size / 3.0
	for i := 1; i <= 2; i++ {
		pos := float64(i) * cellSize
		dc.DrawLine(pos, 0, pos, g.Size)
		dc.DrawLine(0, pos, g.Size, pos)
	}
	dc.Stroke()

	return ebiten.NewImageFromImage(dc.Image())
}

func BuildCircle(size float64, lineWidth float64, c color.Color) *ebiten.Image {
	dc := gg.NewContext(int(size), int(size))

	dc.SetColor(c)
	dc.SetLineWidth(lineWidth)

	margin := size * 0.15
	dc.DrawCircle(size/2, size/2, (size/2)-margin)
	dc.Stroke()

	return ebiten.NewImageFromImage(dc.Image())
}

func BuildCross(size float64, lineWidth float64, c color.Color) *ebiten.Image {
	dc := gg.NewContext(int(size), int(size))

	dc.SetColor(c)
	dc.SetLineWidth(lineWidth)

	margin := size * 0.15

	dc.DrawLine(margin, margin, size-margin, size-margin)
	dc.DrawLine(size-margin, margin, margin, size-margin)

	dc.Stroke()

	return ebiten.NewImageFromImage(dc.Image())
}

func (g *Game) Update() error {
	if g.state == StateMenu {

		if inpututil.IsKeyJustPressed(ebiten.Key1) {

			g.botEnabled = false
			g.Init()

			return nil
		}

		if inpututil.IsKeyJustPressed(ebiten.Key2) {

			g.botEnabled = true
			g.Init()

			return nil
		}

		return nil
	}

	switch g.state {
	case 0:
		g.Init()
	case 1:
		currentPlayer := "O"

		if g.round%2 != g.alter {
			currentPlayer = "X"
		}

		if g.botEnabled && currentPlayer == g.botSymbol {
			break
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			if mx/160 < 3 && mx >= 0 && my/160 < 3 && my >= 0 && g.gameBoard[mx/160][my/160] == "" {
				if g.round%2 == 0+g.alter {
					g.DrawSymbol(mx/160, my/160, "O")
					g.gameBoard[mx/160][my/160] = "O"
					g.playing = "X"
				} else {
					g.DrawSymbol(mx/160, my/160, "X")
					g.gameBoard[mx/160][my/160] = "X"
					g.playing = "O"
				}
				g.round++
				g.wins(g.CheckWin())

			}
		}
		break

	case 2:
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.Load()
		}
		break
	}
	if inpututil.KeyPressDuration(ebiten.KeyR) == 60 {
		g.Load()
		g.ResetPoints()
	}
	if inpututil.KeyPressDuration(ebiten.KeyEscape) == 60 {
		os.Exit(0)
	}

	if g.botEnabled && g.win == "" {

		currentPlayer := "O"

		if g.round%2 != g.alter {
			currentPlayer = "X"
		}

		if currentPlayer == g.botSymbol {

			move := ai.GetMove(g.gameBoard)

			g.DrawSymbol(
				move.X,
				move.Y,
				g.botSymbol,
			)

			g.gameBoard[move.X][move.Y] =
				g.botSymbol

			if g.botSymbol == "O" {
				g.playing = "X"
			} else {
				g.playing = "O"
			}

			g.round++

			g.wins(g.CheckWin())
		}
	}
	return nil
}

func keyChangeColor(key ebiten.Key, screen *ebiten.Image) {
	if inpututil.KeyPressDuration(key) > 1 {
		var msgText string
		var colorText color.RGBA
		ascent := float64(normalText.Metrics().Ascent) / 64
		colorChange := 255 - (255 / 60 * uint8(inpututil.KeyPressDuration(key)))
		if key == ebiten.KeyEscape {
			msgText = fmt.Sprintf("CLOSING...")
			colorText = color.RGBA{R: 255, G: colorChange, B: colorChange, A: 255}
		} else if key == ebiten.KeyR {
			msgText = fmt.Sprintf("RESETING...")
			colorText = color.RGBA{R: colorChange, G: 255, B: 255, A: 255}
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(sWidth/2, float64(sHeight-30)-ascent)
		op.ColorScale.ScaleWithColor(colorText)
		text.Draw(screen, msgText, text.NewGoXFace(normalText), op)
	}
}

func (g *Game) Draw(screen *ebiten.Image) {

	if g.state == StateMenu {

		op1 := &text.DrawOptions{}
		op1.GeoM.Translate(100, 150)

		text.Draw(
			screen,
			"1 - Joueur vs Joueur",
			text.NewGoXFace(normalText),
			op1,
		)

		op2 := &text.DrawOptions{}
		op2.GeoM.Translate(100, 220)

		text.Draw(
			screen,
			"2 - Joueur vs IA",
			text.NewGoXFace(normalText),
			op2,
		)

		return
	}

	screen.DrawImage(boardImage, nil)
	screen.DrawImage(gameImage, nil)
	mx, my := ebiten.CursorPosition()

	msgFPS := fmt.Sprintf("TPS: %0.2f\nFPS: %0.2f", ebiten.CurrentTPS(), ebiten.CurrentFPS())
	lineSpacing := float64(normalText.Metrics().Height) / 64
	ascent := float64(normalText.Metrics().Ascent) / 64
	opFPS := &text.DrawOptions{}
	opFPS.LineSpacing = lineSpacing
	opFPS.GeoM.Translate(0, float64(sHeight-30)-lineSpacing-ascent)
	opFPS.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, msgFPS, text.NewGoXFace(normalText), opFPS)

	keyChangeColor(ebiten.KeyEscape, screen)
	keyChangeColor(ebiten.KeyR, screen)
	msgOX := fmt.Sprintf("O: %v | X: %v", g.pointsO, g.pointsX)
	opOX := &text.DrawOptions{}
	opOX.GeoM.Translate(sWidth/2, float64(sHeight-5)-ascent)
	opOX.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, msgOX, text.NewGoXFace(normalText), opOX)
	if g.win != "" {
		msgWin := fmt.Sprintf("%v wins!", g.win)
		opWin := &text.DrawOptions{}
		opWin.LineSpacing = float64(bigText.Metrics().Height) / 64
		opWin.GeoM.Translate(70, 200-float64(bigText.Metrics().Ascent)/64)
		opWin.ColorScale.ScaleWithColor(color.RGBA{G: 50, B: 200, A: 255})
		text.Draw(screen, msgWin, text.NewGoXFace(bigText), opWin)
	}
	msg := fmt.Sprintf("%v", g.playing)
	opPlaying := &text.DrawOptions{}
	opPlaying.GeoM.Translate(float64(mx), float64(my)-ascent)
	opPlaying.ColorScale.ScaleWithColor(color.RGBA{G: 255, A: 255})
	text.Draw(screen, msg, text.NewGoXFace(normalText), opPlaying)
}

func (g *Game) DrawSymbol(x, y int, sym string) {
	op := &ebiten.DrawImageOptions{}

	op.GeoM.Translate(
		float64(x*160+7),
		float64(y*160+7),
	)

	switch sym {
	case "O":
		gameImage.DrawImage(circleImage, op)

	case "X":
		gameImage.DrawImage(crossImage, op)
	}
}

func (g *Game) Init() {

	re := newRandom().Intn(2)

	if re == 0 {
		g.playing = "O"
		g.alter = 0
	} else {
		g.playing = "X"
		g.alter = 1
	}

	if g.botEnabled {

		if re == 0 {
			g.playerSymbol = "O"
			g.botSymbol = "X"
		} else {
			g.playerSymbol = "X"
			g.botSymbol = "O"
		}

	}

	g.Load()
	g.ResetPoints()
}

func (g *Game) Load() {
	gameImage.Clear()
	g.gameBoard = [3][3]string{{"", "", ""}, {"", "", ""}, {"", "", ""}}
	g.round = 0
	if g.alter == 0 {
		g.playing = "X"
		g.alter = 1
	} else if g.alter == 1 {
		g.playing = "O"
		g.alter = 0
	}
	g.win = ""
	g.state = 1
}

func (g *Game) wins(winner string) {
	if winner == "O" {
		g.win = "O"
		g.pointsO++
		g.state = 2
	} else if winner == "X" {
		g.win = "X"
		g.pointsX++
		g.state = 2
	} else if winner == "tie" {
		g.win = "No one\n"
		g.state = 2
	}
}

func (g *Game) CheckWin() string {
	for i := range g.gameBoard {
		if g.gameBoard[i][0] != "" &&
			g.gameBoard[i][0] == g.gameBoard[i][1] &&
			g.gameBoard[i][1] == g.gameBoard[i][2] {

			return g.gameBoard[i][0]
		}

	}
	for i := range g.gameBoard {
		if g.gameBoard[0][i] != "" &&
			g.gameBoard[0][i] == g.gameBoard[1][i] &&
			g.gameBoard[1][i] == g.gameBoard[2][i] {

			return g.gameBoard[0][i]
		}
	}
	if g.gameBoard[1][1] != "" &&
		((g.gameBoard[0][0] == g.gameBoard[1][1] &&
			g.gameBoard[1][1] == g.gameBoard[2][2]) ||
			(g.gameBoard[0][2] == g.gameBoard[1][1] &&
				g.gameBoard[1][1] == g.gameBoard[2][0])) {

		return g.gameBoard[1][1]
	}
	if g.round == 8 {
		return "tie"
	}
	return ""
}

func (g *Game) ResetPoints() {
	g.pointsO = 0
	g.pointsX = 0
}

func init() {
	tt, err := opentype.Parse(fonts.MPlus1pRegular_ttf)
	if err != nil {
		log.Fatal(err)
	}
	normalText, err = opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}
	bigText, err = opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    bigFontSize,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func newRandom() *rand.Rand {
	s1 := rand.NewSource(time.Now().UnixNano())
	return rand.New(s1)
}

func (g *Game) Layout(int, int) (int, int) {
	return sWidth, sHeight
}

func main() {
	grid := Grid{
		Size:      float64(sWidth),
		LineWidth: 6,
		Color:     color.RGBA{75, 75, 88, 8},
	}
	boardImage = grid.BuildGrid()
	circleImage = BuildCircle(160, 6, color.RGBA{210, 211, 38, 8})
	crossImage = BuildCross(160, 6, color.RGBA{100, 92, 245, 8})
	game := &Game{
		state: StateMenu,
	}
	ebiten.SetWindowSize(sWidth, sHeight)
	ebiten.SetWindowTitle("TicTacToe")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
