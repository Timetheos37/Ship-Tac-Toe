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
		rng: rand.New(
			rand.NewSource(time.Now().UnixNano()),
		),
	}
}

func (b *Bot) GetMove(board [3][3]string) Move {

	if move, ok := b.findWinningMove(board, "X"); ok {
		return move
	}

	if move, ok := b.findWinningMove(board, "O"); ok {
		return move
	}

	if board[1][1] == "" {
		return Move{1, 1}
	}

	corners := []Move{
		{0, 0},
		{0, 2},
		{2, 0},
		{2, 2},
	}

	for _, c := range corners {
		if board[c.X][c.Y] == "" {
			return c
		}
	}

	var free []Move

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {
			if board[x][y] == "" {
				free = append(free, Move{x, y})
			}
		}
	}

	return free[b.rng.Intn(len(free))]
}

func (b *Bot) findWinningMove(board [3][3]string, symbol string) (Move, bool) {

	for x := 0; x < 3; x++ {
		for y := 0; y < 3; y++ {

			if board[x][y] != "" {
				continue
			}

			board[x][y] = symbol

			if checkWin(board, symbol) {
				return Move{x, y}, true
			}

			board[x][y] = ""
		}
	}

	return Move{}, false
}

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
