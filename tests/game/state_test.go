package game_test

import (
	"testing"

	"GoTicTacToe/internal/game"
)

func TestInitChoosesStartingPlayer(t *testing.T) {
	tests := []struct {
		name          string
		startingIndex int
		wantPlayer    string
	}{
		{name: "O starts", startingIndex: 0, wantPlayer: "O"},
		{name: "X starts", startingIndex: 1, wantPlayer: "X"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			round := game.NewRound()
			round.Init(tt.startingIndex, false)

			if round.StartingPlayer != tt.wantPlayer {
				t.Fatalf("StartingPlayer = %q, want %q", round.StartingPlayer, tt.wantPlayer)
			}
			if round.CurrentPlayer() != tt.wantPlayer {
				t.Fatalf("CurrentPlayer() = %q, want %q", round.CurrentPlayer(), tt.wantPlayer)
			}
			if round.State != game.StateGameRunning {
				t.Fatalf("State = %v, want StateGame", round.State)
			}
		})
	}
}

func TestLoadResetsBoardForStartingPlayer(t *testing.T) {
	round := game.NewRound()
	round.Init(0, false)

	round.Board[0][0] = "X"
	round.MoveCount = 1
	round.Load()

	if round.MoveCount != 0 {
		t.Fatalf("MoveCount = %d, want 0", round.MoveCount)
	}
	if round.Board != ([3][3]string{}) {
		t.Fatal("Board was not cleared")
	}
	if round.CurrentPlayer() != "O" {
		t.Fatalf("CurrentPlayer() = %q, want O", round.CurrentPlayer())
	}
}

func TestNextRoundAlternatesStartingPlayer(t *testing.T) {
	round := game.NewRound()
	round.Init(0, false)

	round.NextRound()
	if round.StartingPlayer != "X" {
		t.Fatalf("StartingPlayer = %q, want X", round.StartingPlayer)
	}
	if round.CurrentPlayer() != "X" {
		t.Fatalf("CurrentPlayer() = %q, want X", round.CurrentPlayer())
	}

	round.NextRound()
	if round.StartingPlayer != "O" {
		t.Fatalf("StartingPlayer = %q, want O", round.StartingPlayer)
	}
	if round.CurrentPlayer() != "O" {
		t.Fatalf("CurrentPlayer() = %q, want O", round.CurrentPlayer())
	}
}

func TestNextRoundSwitchesBotSymbols(t *testing.T) {
	round := game.NewRound()
	round.Init(0, true)

	if round.PlayerSymbol != "O" || round.BotSymbol != "X" {
		t.Fatalf("initial symbols = human %q, bot %q; want O, X", round.PlayerSymbol, round.BotSymbol)
	}

	round.NextRound()

	if round.StartingPlayer != "X" {
		t.Fatalf("StartingPlayer = %q, want X", round.StartingPlayer)
	}
	if round.PlayerSymbol != "X" || round.BotSymbol != "O" {
		t.Fatalf("next symbols = human %q, bot %q; want X, O", round.PlayerSymbol, round.BotSymbol)
	}
}

func TestPlayAlternatesCurrentPlayer(t *testing.T) {
	round := game.NewRound()
	round.Init(0, false)

	symbol, played := round.Play(0, 0)
	if !played || symbol != "O" {
		t.Fatalf("first Play() = (%q, %v), want (O, true)", symbol, played)
	}
	if round.CurrentPlayer() != "X" {
		t.Fatalf("CurrentPlayer() = %q, want X", round.CurrentPlayer())
	}

	symbol, played = round.Play(1, 1)
	if !played || symbol != "X" {
		t.Fatalf("second Play() = (%q, %v), want (X, true)", symbol, played)
	}
	if round.CurrentPlayer() != "O" {
		t.Fatalf("CurrentPlayer() = %q, want O", round.CurrentPlayer())
	}
}
