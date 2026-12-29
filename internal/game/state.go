package game

import (
	"math/rand"
	"time"
)

// State identifies the current phase of the game.
type State int

// State values identify the menu, active game, and game-over phases.
const (
	StateMenu               State = iota // StateMenu shows the game-mode selection.
	StateOnlineWaiting                   // StateOnlineWaiting waits for an Online opponent.
	StateOnlineError                     // StateOnlineError indicates an Online connection failure.
	StateOnlineDisconnected              // StateOnlineDisconnected indicates that the opponent disconnected.
	StateGameRunning                     // StateGame indicates that a round is in progress.
	StateGameOver                        // StateGameOver indicates that a round has ended.
)

// Phase identifies the current Try & Guess step.
type Phase int

const (
	PhaseTry Phase = iota
	PhaseGuess
)

// Round contains the state and rules of a Tic-Tac-Toe round.
type Round struct {
	Playing          string       // Playing is the symbol shown as the active player.
	State            State        // State is the current phase of the round.
	Board            [3][3]string // Board contains the symbols placed in each cell.
	MoveCount        int          // MoveCount is the number of moves already played.
	PointsO          int          // PointsO is O's score.
	PointsX          int          // PointsX is X's score.
	Win              string       // Win identifies the round winner or tie.
	StartingPlayer   string       // StartingPlayer is the symbol that starts the current round.
	BotEnabled       bool         // BotEnabled indicates whether the bot is active.
	OnlineEnabled    bool         // OnlineEnabled indicates whether Online multiplayer is selected.
	BotSymbol        string       // BotSymbol is the symbol used by the bot.
	PlayerSymbol     string       // PlayerSymbol is the symbol used by the human player.
	CurrentPhase     Phase
	TryCell          Cell
	TryPlayer        string
	GuessedCorrectly bool
}

type Cell struct {
	X int
	Y int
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
	m.OnlineEnabled = false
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
	m.State = StateGameRunning
	m.CurrentPhase = PhaseTry
	m.TryCell = Cell{X: -1, Y: -1}
	m.TryPlayer = ""
	m.GuessedCorrectly = false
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
	switch winner {
	case "O":
		m.Win = "O"
		m.PointsO++
		m.State = StateGameOver

	case "X":
		m.Win = "X"
		m.PointsX++
		m.State = StateGameOver

	case "tie":
		m.Win = "No one\n"
		m.State = StateGameOver
	}

}

// ResetPoints resets both player score totals.
func (m *Round) ResetPoints() {
	m.PointsO = 0
	m.PointsX = 0
}

// CurrentActor returns the player who must perform the current action.
func (m *Round) CurrentActor() string {
	player := m.CurrentPlayer()

	if m.CurrentPhase == PhaseGuess {
		if player == "X" {
			return "O"
		}
		return "X"
	}

	return player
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
	if m.State != StateGameRunning || x < 0 || x >= 3 || y < 0 || y >= 3 || m.Board[x][y] != "" {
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

// Try records the cell selected by the current player.
func (m *Round) Try(x, y int) bool {

	if m.State != StateGameRunning || m.CurrentPhase != PhaseTry {
		return false
	}

	if x < 0 || x >= 3 || y < 0 || y >= 3 {
		return false
	}

	if m.Board[x][y] != "" {
		return false
	}

	m.GuessedCorrectly = false
	m.TryCell = Cell{
		X: x,
		Y: y,
	}

	m.TryPlayer = m.CurrentPlayer()

	m.CurrentPhase = PhaseGuess

	return true
}

// Guess checks whether the opponent found the secret Try cell.
func (m *Round) Guess(x, y int) bool {

	if m.State != StateGameRunning || m.CurrentPhase != PhaseGuess {
		return false
	}

	if x < 0 || x >= 3 || y < 0 || y >= 3 {
		return false
	}

	if m.Board[x][y] != "" {
		return false
	}

	// Guess successful: cancel the symbol.
	if x == m.TryCell.X && y == m.TryCell.Y {

		m.MoveCount++

		// No other placement is possible.
		if m.CountFreeCells() == 1 {
			m.RecordWin("tie")
			return true
		}

		m.CurrentPhase = PhaseTry
		m.Playing = m.CurrentPlayer()
		m.GuessedCorrectly = true

		return true
	}

	// Guess failed: place the original symbol.
	m.Board[m.TryCell.X][m.TryCell.Y] = m.TryPlayer

	m.MoveCount++

	m.RecordWin(CheckWin(m.Board))

	if m.State == StateGameRunning {
		m.CurrentPhase = PhaseTry
		m.Playing = m.CurrentPlayer()
	}

	return false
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

// CountFreeCells returns the number of empty cells.
func (m *Round) CountFreeCells() int {
	count := 0

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {
			if m.Board[x][y] == "" {
				count++
			}
		}
	}

	return count
}
