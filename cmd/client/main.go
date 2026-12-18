package main

import (
	"GoTicTacToe/internal/bot"
	"GoTicTacToe/internal/game"
	"GoTicTacToe/internal/ui"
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
	case game.StateGame:
		if g.round.BotEnabled && g.round.CurrentPlayer() == g.round.BotSymbol {
			break
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			if mx >= 0 && my >= 0 && mx/160 < 3 && my/160 < 3 &&
				g.round.Board[mx/160][my/160] == "" {
				symbol, played := g.round.Play(mx/160, my/160)
				if played {
					ui.DrawSymbol(g.gameImage, g.assets, mx/160, my/160, symbol)
				}
			}
		}
		break

	case game.StateGameOver:
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.gameImage.Clear()
			g.round.NextRound()
		}
		break
	}
	if inpututil.KeyPressDuration(ebiten.KeyR) == 60 {
		g.gameImage.Clear()
		g.round.NextRound()
		g.round.ResetPoints()
	}
	if inpututil.KeyPressDuration(ebiten.KeyEscape) == 60 {
		os.Exit(0)
	}

	if g.round.BotEnabled && g.round.Win == "" {
		if g.round.CurrentPlayer() == g.round.BotSymbol {

			move := g.bot.GetMove(g.round.Board)

			ui.DrawSymbol(
				g.gameImage,
				g.assets,
				move.X,
				move.Y,
				g.round.BotSymbol,
			)

			g.round.Play(move.X, move.Y)
		}
	}
	return nil
}

// Draw renders the current game state for one Ebitengine frame.
func (g *Client) Draw(screen *ebiten.Image) {
	ui.RenderGame(screen, g.gameImage, g.assets, ui.RenderState{
		State:   uiState(g.round.State),
		Playing: g.round.Playing,
		PointsO: g.round.PointsO,
		PointsX: g.round.PointsX,
		Win:     g.round.Win,
	})
}

// uiState converts the game state to the renderer's independent state type.
func uiState(state game.State) ui.State {
	switch state {
	case game.StateMenu:
		return ui.StateMenu
	case game.StateGame:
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
