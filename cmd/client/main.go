package main

import (
	"GoTicTacToe/internal/bot"
	"GoTicTacToe/internal/game"
	"GoTicTacToe/internal/ui"
	"fmt"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Client adapts the round state and assets to Ebitengine's Game interface.
type Client struct {
	round     *game.Round
	bot       *bot.Bot
	assets    *ui.Assets
	gameImage *ebiten.Image
}

// Update advances the game state for one Ebitengine update.
func (g *Client) Update() error {
	if g.round.State == game.StateMenu {

		if inpututil.IsKeyJustPressed(ebiten.Key1) {

			g.round.BotEnabled = false
			g.Init()

			return nil
		}

		if inpututil.IsKeyJustPressed(ebiten.Key2) {

			g.round.BotEnabled = true
			g.Init()

			return nil
		}

		return nil
	}

	switch g.round.State {
	case game.StateGameRunning:
		if g.round.BotEnabled && g.round.CurrentActor() == g.round.BotSymbol {
			break
		}
		if inpututil.IsMouseButtonJustPressed(
			ebiten.MouseButtonLeft,
		) {
			mx, my := ebiten.CursorPosition()

			x := mx / 160
			y := my / 160

			if mx >= 0 && my >= 0 &&
				x < 3 && y < 3 &&
				g.round.Board[x][y] == "" {

				switch g.round.CurrentPhase {

				case game.PhaseTry:
					// First click: choose a secret cell.
					g.round.Try(x, y)

				case game.PhaseGuess:
					// Second click: guess the secret cell.
					g.round.Guess(x, y)

					// Update the visible board.
					g.refreshBoard()
				}
			}
		}

	case game.StateGameOver:
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.gameImage.Clear()
			g.round.NextRound()
		}
	}
	if inpututil.KeyPressDuration(ebiten.KeyR) == 60 {
		g.gameImage.Clear()
		g.round.NextRound()
		g.round.ResetPoints()
	}
	if inpututil.KeyPressDuration(ebiten.KeyEscape) == 60 {
		os.Exit(0)
	}

	if g.round.BotEnabled &&
		g.round.State == game.StateGameRunning &&
		g.round.CurrentActor() == g.round.BotSymbol {

		switch g.round.CurrentPhase {

		case game.PhaseTry:

			move := g.bot.PlayTry(
				g.round.Board,
				g.round.BotSymbol,
				g.round.PlayerSymbol,
			)

			if move.X >= 0 && move.Y >= 0 {
				g.round.Try(move.X, move.Y)
			}

		case game.PhaseGuess:

			move := g.bot.PlayGuess(
				g.round.Board,
				g.round.BotSymbol,
				g.round.PlayerSymbol,
			)

			if move.X >= 0 && move.Y >= 0 {
				g.round.Guess(move.X, move.Y)

				g.refreshBoard()
			}
		}
	}

	return nil
}

// refreshBoard redraws the symbols actually placed on the board.
func (g *Client) refreshBoard() {
	g.gameImage.Clear()

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {
			symbol := g.round.Board[x][y]

			if symbol != "" {
				ui.DrawSymbol(
					g.gameImage,
					g.assets,
					x,
					y,
					symbol,
				)
			}
		}
	}
}

// Draw renders the current game state for one Ebitengine frame.
func (g *Client) Draw(screen *ebiten.Image) {
	ui.RenderGame(screen, g.gameImage, g.assets, ui.RenderState{
		State:   uiState(g.round.State),
		Playing: g.round.CurrentActor(),
		PointsO: g.round.PointsO,
		PointsX: g.round.PointsX,
		Win:     g.round.Win,
	})
	phase := "TRY"

	if g.round.CurrentPhase == game.PhaseGuess {
		phase = "GUESS"
	}

	fmt.Println("Current phase :", phase)
}

// uiState converts the game state to the renderer's independent state type.
func uiState(state game.State) ui.State {
	switch state {
	case game.StateMenu:
		return ui.StateMenu
	case game.StateGameRunning:
		return ui.StateGame
	case game.StateGameOver:
		return ui.StateGameOver
	default:
		return ui.StateMenu
	}
}

// Init starts a round and resets the persistent score totals.
func (g *Client) Init() {
	re := game.RandomStartingIndex()
	g.round.Init(re, g.round.BotEnabled)
	g.gameImage.Clear()
}

// Layout returns the logical size of the game screen.
func (g *Client) Layout(int, int) (int, int) {
	return ui.BoardSize, ui.WindowHeight
}

func main() {
	assets, err := ui.LoadAssets()
	if err != nil {
		log.Fatal(err)
	}
	ebitenClient := &Client{
		round:     game.NewRound(),
		bot:       bot.New(),
		assets:    assets,
		gameImage: ebiten.NewImage(ui.BoardSize, ui.BoardSize),
	}
	ebiten.SetWindowSize(ui.BoardSize, ui.WindowHeight)
	ebiten.SetWindowTitle("TicTacToe")
	if err := ebiten.RunGame(ebitenClient); err != nil {
		log.Fatal(err)
	}
}
