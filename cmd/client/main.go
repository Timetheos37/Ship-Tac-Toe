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
	round          *game.Round
	bot            *bot.Bot
	assets         *ui.Assets
	gameImage      *ebiten.Image
	onlineConn     *network.Conn
	onlineRole     string
	localSym       string
	onlineStatus   string
	onlineGuestURL string
}

// Update advances the game state for one Ebitengine update.
func (g *Client) Update() error {
	if g.round.State == game.StateMenu {

		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			g.round.BotEnabled = true
			g.round.OnlineEnabled = false
			g.Init()

			return nil
		}

		if inpututil.IsKeyJustPressed(ebiten.Key2) {
			g.startOnline(true)
			return nil
		}

		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			switch ui.MenuOptionAt(mx, my) {
			case 1:
				g.round.BotEnabled = true
				g.round.OnlineEnabled = false
				g.Init()
			case 2:
				g.startOnline(true)
			}
		}

		return nil
	}

	if g.round.State == game.StateOnlineWaiting {
		g.pollOnlineMessages()
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			if ui.OnlineCopyButtonAt(mx, my) {
				copyGuestURL(g.onlineGuestURL)
			}
		}
		return nil
	}

	switch g.round.State {
	case game.StateGameRunning:
		g.pollOnlineMessages()
		if g.round.BotEnabled && g.round.CurrentActor() == g.round.BotSymbol {
			break
		}
		if g.round.OnlineEnabled && g.round.CurrentActor() != g.localSym {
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
					if g.round.Try(x, y) && g.round.OnlineEnabled {
						message, err := protocol.EncodeTry(x+1, y+1)
						if err == nil {
							_ = g.onlineConn.Send(message)
						}
					}

				case game.PhaseGuess:
					// Second click: guess the secret cell.
					success := g.round.Guess(x, y)
					if g.round.OnlineEnabled {
						result := byte(0)
						if success {
							result = 1
						}
						message, err := protocol.EncodeGuessResult(x+1, y+1, result)
						if err == nil {
							_ = g.onlineConn.Send(message)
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

// startOnline configures the local Online role and connects to the WebSocket server.
func (g *Client) startOnline(setHostURL bool) {
	if setHostURL {
		setHostRoleURL()
	}
	g.round.BotEnabled = false
	g.round.OnlineEnabled = true
	g.round.State = game.StateOnlineWaiting
	g.onlineRole = onlineRole()
	g.onlineGuestURL = guestURL()
	g.localSym = "X"
	if g.onlineRole == "host" {
		g.localSym = "O"
	}
	conn, err := network.Dial(g.onlineRole)
	if err == nil {
		g.onlineConn = conn
		return
	}
	log.Printf("Online connection failed: %v", err)
	g.onlineStatus = err.Error()
	g.round.State = game.StateOnlineError
}

// pollOnlineMessages applies queued Online start and game messages to the round.
func (g *Client) pollOnlineMessages() {
	if g.onlineConn == nil || !g.round.OnlineEnabled {
		return
	}
	select {
	case err := <-g.onlineConn.Errors():
		g.onlineStatus = err.Error()
		g.round.State = game.StateOnlineDisconnected
		return
	case payload, ok := <-g.onlineConn.Messages():
		if !ok {
			g.onlineStatus = "The online server closed the connection."
			g.round.State = game.StateOnlineDisconnected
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
		g.applyOnlineMessage(message)
	default:
	}
}

// applyOnlineMessage validates and applies one received protocol message when
// it is the remote player's action.
func (g *Client) applyOnlineMessage(message byte) {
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
		State:         uiState(g.round.State),
		Playing:       g.round.CurrentActor(),
		PointsO:       g.round.PointsO,
		PointsX:       g.round.PointsX,
		Win:           g.round.Win,
		Status:        g.onlineStatus,
		GuestURL:      g.onlineGuestURL,
		OnlineEnabled: g.round.OnlineEnabled,
		BotEnabled:    g.round.BotEnabled,
		LocalTurn:     g.localTurn(),
		Action:        g.currentActionText(),
	})
}

// localTurn reports whether the human-controlled side can act.
func (g *Client) localTurn() bool {
	if g.round.OnlineEnabled {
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
	case game.StateOnlineWaiting:
		return ui.StateOnlineWaiting
	case game.StateOnlineError:
		return ui.StateOnlineError
	case game.StateOnlineDisconnected:
		return ui.StateOnlineDisconnected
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
	if hasExplicitOnlineRole() {
		ebitenClient.startOnline(false)
	}
	ebiten.SetWindowSize(ui.WindowWidth, ui.WindowHeight)
	ebiten.SetWindowTitle("TicTacToe")
	if err := ebiten.RunGame(ebitenClient); err != nil {
		log.Fatal(err)
	}
}
