package main

import (
	"GoTicTacToe/internal/bot"
	"GoTicTacToe/internal/game"
	"GoTicTacToe/internal/network"
	"GoTicTacToe/internal/protocol"
	"GoTicTacToe/internal/ui"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Client adapts the round state and assets to Ebitengine's Game interface.
type Client struct {
	round       *game.Round
	bot         *bot.Bot
	assets      *ui.Assets
	gameImage   *ebiten.Image
	lanConn     *network.Conn
	lanRole     string
	localSym    string
	lanStatus   string
	lanGuestURL string
}

// Update advances the game state for one Ebitengine update.
func (g *Client) Update() error {
	if g.round.State == game.StateMenu {

		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			g.round.BotEnabled = true
			g.round.LANEnabled = false
			g.Init()

			return nil
		}

		if inpututil.IsKeyJustPressed(ebiten.Key2) {
			g.startLAN(true)
			return nil
		}

		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			switch ui.MenuOptionAt(mx, my) {
			case 1:
				g.round.BotEnabled = true
				g.round.LANEnabled = false
				g.Init()
			case 2:
				g.startLAN(true)
			}
		}

		return nil
	}

	if g.round.State == game.StateLANWaiting {
		g.pollLANMessages()
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			if ui.LANCopyButtonAt(mx, my) {
				copyGuestURL(g.lanGuestURL)
			}
		}
		return nil
	}

	switch g.round.State {
	case game.StateGameRunning:
		g.pollLANMessages()
		if g.round.BotEnabled && g.round.CurrentActor() == g.round.BotSymbol {
			break
		}
		if g.round.LANEnabled && g.round.CurrentActor() != g.localSym {
			break
		}
		if inpututil.IsMouseButtonJustPressed(
			ebiten.MouseButtonLeft,
		) {
			mx, my := ebiten.CursorPosition()

			mx -= ui.BoardOffsetX
			my -= ui.BoardOffsetY
			x := mx / ui.CellSize
			y := my / ui.CellSize

			if mx >= 0 && my >= 0 &&
				x < 3 && y < 3 &&
				g.round.Board[x][y] == "" {

				switch g.round.CurrentPhase {

				case game.PhaseTry:
					// First click: choose a secret cell.
					if g.round.Try(x, y) && g.round.LANEnabled {
						message, err := protocol.EncodeTry(x+1, y+1)
						if err == nil {
							_ = g.lanConn.Send(message)
						}
					}

				case game.PhaseGuess:
					// Second click: guess the secret cell.
					success := g.round.Guess(x, y)
					if g.round.LANEnabled {
						result := byte(0)
						if success {
							result = 1
						}
						message, err := protocol.EncodeGuessResult(x+1, y+1, result)
						if err == nil {
							_ = g.lanConn.Send(message)
						}
					}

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

// startLAN configures the local LAN role and connects to the WebSocket server.
func (g *Client) startLAN(setHostURL bool) {
	if setHostURL {
		setHostRoleURL()
	}
	g.round.BotEnabled = false
	g.round.LANEnabled = true
	g.round.State = game.StateLANWaiting
	g.lanRole = lanRole()
	g.lanGuestURL = guestURL()
	g.localSym = "X"
	if g.lanRole == "host" {
		g.localSym = "O"
	}
	conn, err := network.Dial(g.lanRole)
	if err == nil {
		g.lanConn = conn
		return
	}
	log.Printf("LAN connection failed: %v", err)
	g.lanStatus = err.Error()
	g.round.State = game.StateLANError
}

// pollLANMessages applies queued LAN start and game messages to the round.
func (g *Client) pollLANMessages() {
	if g.lanConn == nil || !g.round.LANEnabled {
		return
	}
	select {
	case err := <-g.lanConn.Errors():
		g.lanStatus = err.Error()
		g.round.State = game.StateLANDisconnected
		return
	case payload, ok := <-g.lanConn.Messages():
		if !ok {
			g.lanStatus = "The LAN server closed the connection."
			g.round.State = game.StateLANDisconnected
			return
		}
		if len(payload) != 1 {
			return
		}
		message := payload[0]
		if message == network.StartMessage {
			g.round.StartingPlayer = "O"
			g.round.Load()
			g.gameImage.Clear()
			return
		}
		g.applyLANMessage(message)
	default:
	}
}

// applyLANMessage validates and applies one received protocol message when
// it is the remote player's action.
func (g *Client) applyLANMessage(message byte) {
	decoded, err := protocol.DecodeMessage([]byte{message})
	if err != nil {
		return
	}
	x := int((decoded&0xc0)>>6) - 1
	y := int((decoded&0x30)>>4) - 1

	remoteActor := "X"
	if g.localSym == "X" {
		remoteActor = "O"
	}
	if g.round.CurrentActor() != remoteActor {
		return
	}

	if decoded&(1<<3) == 0 {
		if g.round.CurrentPhase == game.PhaseTry {
			g.round.Try(x, y)
		}
		return
	}
	if g.round.CurrentPhase == game.PhaseGuess {
		g.round.Guess(x, y)
		g.refreshBoard()
	}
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
		State:      uiState(g.round.State),
		Playing:    g.round.CurrentActor(),
		PointsO:    g.round.PointsO,
		PointsX:    g.round.PointsX,
		Win:        g.round.Win,
		Status:     g.lanStatus,
		GuestURL:   g.lanGuestURL,
		LANEnabled: g.round.LANEnabled,
		BotEnabled: g.round.BotEnabled,
		LocalTurn:  g.localTurn(),
		Action:     g.currentActionText(),
	})
}

// localTurn reports whether the human-controlled side can act.
func (g *Client) localTurn() bool {
	if g.round.LANEnabled {
		return g.round.CurrentActor() == g.localSym
	}
	if g.round.BotEnabled {
		return g.round.CurrentActor() == g.round.PlayerSymbol
	}
	return true
}

// currentActionText returns the name of the action currently in progress.
func (g *Client) currentActionText() string {
	if g.round.GuessedCorrectly && g.round.CurrentPhase == game.PhaseTry {
		return "You guessed correctly! Play (again) : Try"
	}
	if g.round.CurrentPhase == game.PhaseGuess {
		return "Guess"
	}
	return "Try"
}

// uiState converts the game state to the renderer's independent state type.
func uiState(state game.State) ui.State {
	switch state {
	case game.StateMenu:
		return ui.StateMenu
	case game.StateLANWaiting:
		return ui.StateLANWaiting
	case game.StateLANError:
		return ui.StateLANError
	case game.StateLANDisconnected:
		return ui.StateLANDisconnected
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
	return ui.WindowWidth, ui.WindowHeight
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
	if hasExplicitLANRole() {
		ebitenClient.startLAN(false)
	}
	ebiten.SetWindowSize(ui.WindowWidth, ui.WindowHeight)
	ebiten.SetWindowTitle("TicTacToe")
	if err := ebiten.RunGame(ebitenClient); err != nil {
		log.Fatal(err)
	}
}
