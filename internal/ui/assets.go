package ui

import (
	"image/color"

	"github.com/fogleman/gg"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// BoardSize is the width and height of the game board.
const BoardSize = 420

// CellSize is the width and height of one board cell.
const CellSize = BoardSize / 3

var (
	activeBoardColor   = color.RGBA{R: 148, G: 123, B: 86, A: 255}
	inactiveBoardColor = color.RGBA{R: 77, G: 73, B: 80, A: 255}
)

// Font configuration used to create the normal and large text faces.
const (
	fontSize    = 15  // size in points of the normal text face
	bigFontSize = 100 // size in points of the large text face
	dpi         = 72  // display resolution used to create the text faces
)

// Assets contains the images and fonts used by the client. NormalText and
// BigText are the normal and large text faces; Board, Circle, and Cross are
// the corresponding static images.
type Assets struct {
	NormalText    font.Face     // normal text face
	BigText       font.Face     // large text face
	Board         *ebiten.Image // default 3x3 board grid
	ActiveBoard   *ebiten.Image // board grid shown when the local human player can act
	InactiveBoard *ebiten.Image // board grid shown while a remote player or bot can act
	Circle        *ebiten.Image // circle symbol
	Cross         *ebiten.Image // cross symbol
}

// Grid describes a board grid. Size is the image width and height, LineWidth
// is the thickness of the grid lines, and Color is the line color.
type Grid struct {
	Size      float64     // image width and height
	LineWidth float64     // thickness of the grid lines
	Color     color.Color // line color
}

// LoadAssets loads the configured fonts and creates the static board and
// symbol images. It returns an error if the font cannot be parsed or a font
// face cannot be created.
func LoadAssets() (*Assets, error) {
	parsedFont, err := opentype.Parse(fonts.MPlus1pRegular_ttf)
	if err != nil {
		return nil, err
	}

	normalText, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}

	bigText, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    bigFontSize,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}

	board := (&Grid{
		Size:      BoardSize,
		LineWidth: 6,
		Color:     color.RGBA{75, 75, 88, 255},
	}).BuildGrid()
	activeBoard := (&Grid{
		Size:      BoardSize,
		LineWidth: 6,
		Color:     activeBoardColor,
	}).BuildGrid()
	inactiveBoard := (&Grid{
		Size:      BoardSize,
		LineWidth: 6,
		Color:     inactiveBoardColor,
	}).BuildGrid()

	return &Assets{
		NormalText:    normalText,
		BigText:       bigText,
		Board:         board,
		ActiveBoard:   activeBoard,
		InactiveBoard: inactiveBoard,
		Circle:        BuildCircle(CellSize, 6, color.RGBA{210, 211, 38, 255}),
		Cross:         BuildCross(CellSize, 6, color.RGBA{100, 92, 245, 255}),
	}, nil
}

// BuildGrid creates and returns a 3x3 board grid image using g's size, line
// width, and color.
func (g *Grid) BuildGrid() *ebiten.Image {
	dc := gg.NewContext(int(g.Size), int(g.Size))
	dc.SetColor(g.Color)
	dc.SetLineWidth(g.LineWidth)
	dc.SetLineCapRound()

	cellSize := g.Size / 3
	for i := 1; i <= 2; i++ {
		pos := float64(i) * cellSize
		dc.DrawLine(pos, 0, pos, g.Size)
		dc.DrawLine(0, pos, g.Size, pos)
	}
	dc.Stroke()

	return ebiten.NewImageFromImage(dc.Image())
}

// BuildCircle creates and returns a circle image with the requested size,
// line width, and color.
func BuildCircle(size float64, lineWidth float64, c color.Color) *ebiten.Image {
	dc := gg.NewContext(int(size), int(size))
	dc.SetColor(c)
	dc.SetLineWidth(lineWidth)

	margin := size * 0.15
	dc.DrawCircle(size/2, size/2, size/2-margin)
	dc.Stroke()

	return ebiten.NewImageFromImage(dc.Image())
}

// BuildCross creates and returns a cross image with the requested size, line
// width, and color.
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
