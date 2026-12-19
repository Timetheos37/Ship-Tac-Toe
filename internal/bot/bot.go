package bot

import (
	"math/rand"
	"time"
)

type Move struct {
	X int
	Y int
}

type Bot struct {
	rng *rand.Rand
}

func New() *Bot {
	return &Bot{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GetMove conserve la compatibilité avec l'ancien appel.
// Pour un symbole aléatoire, utiliser PlayTry à la place.
func (b *Bot) GetMove(board [3][3]string) Move {
	return b.PlayTry(board, "X", "O")
}

// PlayTry choisit le meilleur placement avec Minimax.
func (b *Bot) PlayTry(
	board [3][3]string,
	botSymbol string,
	playerSymbol string,
) Move {

	bestScore := -1000
	bestMove := Move{-1, -1}

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {

			if board[x][y] != "" {
				continue
			}

			board[x][y] = botSymbol

			score := minimax(
				board,
				1,
				false,
				botSymbol,
				playerSymbol,
			)

			board[x][y] = ""

			if score > bestScore {
				bestScore = score
				bestMove = Move{x, y}
			}
		}
	}

	return bestMove
}

// Minimax explore les coups possibles.
func minimax(
	board [3][3]string,
	depth int,
	maximizing bool,
	botSymbol string,
	playerSymbol string,
) int {

	if checkWin(board, botSymbol) {
		return 10 - depth
	}

	if checkWin(board, playerSymbol) {
		return depth - 10
	}

	if isBoardFull(board) {
		return 0
	}

	if maximizing {
		bestScore := -1000

		for x := 0; x < 3; x++ {
			for y := 0; y < 3; y++ {

				if board[x][y] != "" {
					continue
				}

				board[x][y] = botSymbol

				score := minimax(
					board,
					depth+1,
					false,
					botSymbol,
					playerSymbol,
				)

				board[x][y] = ""

				if score > bestScore {
					bestScore = score
				}
			}
		}

		return bestScore
	}

	bestScore := 1000

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {

			if board[x][y] != "" {
				continue
			}

			board[x][y] = playerSymbol

			score := minimax(
				board,
				depth+1,
				true,
				botSymbol,
				playerSymbol,
			)

			board[x][y] = ""

			if score < bestScore {
				bestScore = score
			}
		}
	}

	return bestScore
}

// PlayGuess tente de deviner la case adverse.
// Il privilégie les cases qui permettraient à l'adversaire de gagner.
func (b *Bot) PlayGuess(
	board [3][3]string,
	botSymbol string,
	playerSymbol string,
) Move {

	// Bloquer un placement gagnant adverse.
	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {

			if board[x][y] != "" {
				continue
			}

			board[x][y] = playerSymbol

			if checkWin(board, playerSymbol) {
				return Move{x, y}
			}

			board[x][y] = ""
		}
	}

	// Sinon, deviner le centre.
	if board[1][1] == "" {
		return Move{1, 1}
	}

	// Sinon, choisir une case libre aléatoirement.
	var free []Move

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {
			if board[x][y] == "" {
				free = append(free, Move{x, y})
			}
		}
	}

	if len(free) == 0 {
		return Move{-1, -1}
	}

	return free[b.rng.Intn(len(free))]
}

// Vérifie si un symbole a gagné.
func checkWin(board [3][3]string, symbol string) bool {

	for i := 0; i < 3; i++ {

		if board[i][0] == symbol &&
			board[i][1] == symbol &&
			board[i][2] == symbol {
			return true
		}

		if board[0][i] == symbol &&
			board[1][i] == symbol &&
			board[2][i] == symbol {
			return true
		}
	}

	if board[0][0] == symbol &&
		board[1][1] == symbol &&
		board[2][2] == symbol {
		return true
	}

	if board[0][2] == symbol &&
		board[1][1] == symbol &&
		board[2][0] == symbol {
		return true
	}

	return false
}

// Vérifie si toutes les cases sont occupées.
func isBoardFull(board [3][3]string) bool {

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {

			if board[x][y] == "" {
				return false
			}
		}
	}

	return true
}
