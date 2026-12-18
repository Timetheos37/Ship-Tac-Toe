package game

import (
	"math/rand"
	"time"
)

// State identifies the current phase of the game.
type State int

// State values identify the menu, active game, and game-over phases.
const (
	StateMenu     State = iota // StateMenu shows the game-mode selection.
	StateGame                  // StateGame indicates that a round is in progress.
	StateGameOver              // StateGameOver indicates that a round has ended.
)

// Round contains the state and rules of a Tic-Tac-Toe round.
type Round struct {
	Playing        string       // Playing is the symbol shown as the active player.
	State          State        // State is the current phase of the round.
	Board          [3][3]string // Board contains the symbols placed in each cell.
	MoveCount      int          // MoveCount is the number of moves already played.
	PointsO        int          // PointsO is O's score.
	PointsX        int          // PointsX is X's score.
	Win            string       // Win identifies the round winner or tie.
	StartingPlayer string       // StartingPlayer is the symbol that starts the current round.
	BotEnabled     bool         // BotEnabled indicates whether the bot is active.
	BotSymbol      string       // BotSymbol is the symbol used by the bot.
	PlayerSymbol   string       // PlayerSymbol is the symbol used by the human player.
}

// NewRound creates a round in the menu state.
func NewRound() *Round {
	return &Round{State: StateMenu}
}

// RandomStartingIndex returns either 0 or 1 to choose the starting symbol.
func RandomStartingIndex() int {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	return random.Intn(2)
}

// Init starts a round using startingIndex to choose the starting symbol and
// configures the bot symbols when botEnabled is true.
func (m *Round) Init(startingIndex int, botEnabled bool) {
	m.BotEnabled = botEnabled
	if startingIndex == 0 {
		m.StartingPlayer = "O"
	} else {
		m.StartingPlayer = "X"
	}

	m.configurePlayerSymbols()
	m.Load()
	m.ResetPoints()
}

// Load clears the board and starts a new round.
func (m *Round) Load() {
	m.Board = [3][3]string{{"", "", ""}, {"", "", ""}, {"", "", ""}}
	m.MoveCount = 0
	m.Playing = m.StartingPlayer
	m.Win = ""
	m.State = StateGame
}

// NextRound alternates the starting player, then loads the next round.
func (m *Round) NextRound() {
	if m.StartingPlayer == "O" {
		m.StartingPlayer = "X"
	} else {
		m.StartingPlayer = "O"
	}
	m.configurePlayerSymbols()
	m.Load()
}

// configurePlayerSymbols assigns the starting symbol to the human and the
// other symbol to the bot when bot mode is enabled.
func (m *Round) configurePlayerSymbols() {
	if !m.BotEnabled {
		return
	}
	if m.StartingPlayer == "O" {
		m.PlayerSymbol = "O"
		m.BotSymbol = "X"
	} else {
		m.PlayerSymbol = "X"
		m.BotSymbol = "O"
	}
}

// RecordWin records the round result and advances the round to game over.
func (m *Round) RecordWin(winner string) {
	if winner == "O" {
		m.Win = "O"
		m.PointsO++
		m.State = StateGameOver
	} else if winner == "X" {
		m.Win = "X"
		m.PointsX++
		m.State = StateGameOver
	} else if winner == "tie" {
		m.Win = "No one\n"
		m.State = StateGameOver
	}
}

// ResetPoints resets both player score totals.
func (m *Round) ResetPoints() {
	m.PointsO = 0
	m.PointsX = 0
}

// CurrentPlayer returns the symbol of the player who should act now.
func (m *Round) CurrentPlayer() string {
	if m.MoveCount%2 == 0 {
		if m.StartingPlayer == "O" {
			return "O"
		}
		return "X"
	}
	if m.StartingPlayer == "O" {
		return "X"
	}
	return "O"
}

// Play places the current player's symbol at x, y and returns that symbol.
// It returns false when the round is not active or the coordinates are outside
// the board or already used.
func (m *Round) Play(x, y int) (string, bool) {
	if m.State != StateGame || x < 0 || x >= 3 || y < 0 || y >= 3 || m.Board[x][y] != "" {
		return "", false
	}

	symbol := m.CurrentPlayer()
	m.Board[x][y] = symbol
	m.MoveCount++
	m.Playing = "O"
	if symbol == "O" {
		m.Playing = "X"
	}
	m.RecordWin(CheckWin(m.Board))
	return symbol, true
}

// CheckWin returns the winning symbol, "tie" when the board is full without a
// winner, or an empty string when the game is still in progress.
func CheckWin(board [3][3]string) string {
	for i := range board {
		if board[i][0] != "" &&
			board[i][0] == board[i][1] &&
			board[i][1] == board[i][2] {
			return board[i][0]
		}
	}

	for i := range board {
		if board[0][i] != "" &&
			board[0][i] == board[1][i] &&
			board[1][i] == board[2][i] {
			return board[0][i]
		}
	}

	if board[1][1] != "" &&
		((board[0][0] == board[1][1] && board[1][1] == board[2][2]) ||
			(board[0][2] == board[1][1] && board[1][1] == board[2][0])) {
		return board[1][1]
	}

	for x := range board {
		for y := range board[x] {
			if board[x][y] == "" {
				return ""
			}
		}
	}
	return "tie"
}
