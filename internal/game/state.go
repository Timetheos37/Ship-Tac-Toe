package game
package game

type GameState int

const (
	StateTry GameState = iota
	StateGuess
	StateGameOver
)

type Cell struct {
	X int
	Y int
}

type Game struct {
	Board [3][3]string

	State GameState

	CurrentPlayer string
	TryCell       Cell

	Winner string
	Round  int
}

// Initialise une nouvelle partie
func NewGame() *Game {
	return &Game{
		State:         StateTry,
		CurrentPlayer: "X",
	}
}

// Vérifie si une case est valide et libre
func (g *Game) IsValidCell(x, y int) bool {
	if x < 0 || x >= 3 || y < 0 || y >= 3 {
		return false
	}

	return g.Board[x][y] == ""
}

// Le joueur choisit secrètement une case
func (g *Game) Try(x, y int) bool {
	if g.State != StateTry {
		return false
	}

	if !g.IsValidCell(x, y) {
		return false
	}

	g.TryCell = Cell{
		X: x,
		Y: y,
	}

	g.State = StateGuess

	return true
}

// L'adversaire tente de deviner la case
func (g *Game) Guess(x, y int) bool {
	if g.State != StateGuess {
		return false
	}

	if !g.IsValidCell(x, y) {
		return false
	}

	// GUESS réussi : symbole annulé
	if x == g.TryCell.X && y == g.TryCell.Y {
		g.Round++
		g.NextPlayer()
		return true
	}

	// GUESS raté : symbole placé
	g.Board[g.TryCell.X][g.TryCell.Y] = g.CurrentPlayer

	g.Round++

	// Vérification de la victoire
	winner := g.CheckWin()

	if winner != "" {
		g.Winner = winner
		g.State = StateGameOver
		return false
	}

	// Tour suivant
	g.NextPlayer()

	return false
}

// Change le joueur actif
func (g *Game) NextPlayer() {
	if g.CurrentPlayer == "X" {
		g.CurrentPlayer = "O"
	} else {
		g.CurrentPlayer = "X"
	}

	g.State = StateTry
}

// Vérifie si le plateau est rempli
func (g *Game) IsBoardFull() bool {
	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {
			if g.Board[x][y] == "" {
				return false
			}
		}
	}

	return true
}

// Vérifie les conditions de victoire
func (g *Game) CheckWin() string {
	board := g.Board

	for i := 0; i < 3; i++ {

		// Lignes
		if board[i][0] != "" &&
			board[i][0] == board[i][1] &&
			board[i][1] == board[i][2] {
			return board[i][0]
		}

		// Colonnes
		if board[0][i] != "" &&
			board[0][i] == board[1][i] &&
			board[1][i] == board[2][i] {
			return board[0][i]
		}
	}

	// Diagonale principale
	if board[0][0] != "" &&
		board[0][0] == board[1][1] &&
		board[1][1] == board[2][2] {
		return board[0][0]
	}

	// Diagonale secondaire
	if board[0][2] != "" &&
		board[0][2] == board[1][1] &&
		board[1][1] == board[2][0] {
		return board[0][2]
	}

	// Égalité
	if g.IsBoardFull() {
		return "tie"
	}

	return ""
}
