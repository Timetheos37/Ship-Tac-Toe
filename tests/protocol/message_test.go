package protocol_test

import (
	"errors"
	"testing"

	"GoTicTacToe/internal/protocol"
)

func TestEncodeDecodeMessage(t *testing.T) {
	message, err := protocol.EncodeTry(3, 2)
	if err != nil {
		t.Fatalf("EncodeTry() error = %v", err)
	}

	payload, err := protocol.EncodeMessage(message)
	if err != nil {
		t.Fatalf("EncodeMessage() error = %v", err)
	}
	if len(payload) != 1 {
		t.Fatalf("EncodeMessage() payload length = %d, want 1", len(payload))
	}

	decoded, err := protocol.DecodeMessage(payload)
	if err != nil {
		t.Fatalf("DecodeMessage() error = %v", err)
	}
	if decoded != message {
		t.Fatalf("DecodeMessage() = %08b, want %08b", decoded, message)
	}
}

func TestEncodeActionsAndResult(t *testing.T) {
	tryMessage, err := protocol.EncodeTry(1, 2)
	if err != nil {
		t.Fatalf("EncodeTry() error = %v", err)
	}
	if tryMessage&(1<<3) != 0 {
		t.Fatalf("Try message type bit = 1, want 0")
	}

	guessMessage, err := protocol.EncodeGuess(2, 3)
	if err != nil {
		t.Fatalf("EncodeGuess() error = %v", err)
	}
	if guessMessage&(1<<3) == 0 {
		t.Fatalf("Guess message type bit = 0, want 1")
	}

	failedGuess, err := protocol.EncodeGuessResult(2, 3, 1)
	if err != nil {
		t.Fatalf("EncodeGuessResult() error = %v", err)
	}
	if failedGuess&(1<<2) == 0 {
		t.Fatalf("failed Guess result bit = 0, want 1")
	}
}

func TestInvalidCoordinates(t *testing.T) {
	for _, coordinates := range [][2]int{{0, 1}, {4, 1}, {1, 0}, {1, 4}} {
		if _, err := protocol.EncodeTry(coordinates[0], coordinates[1]); !errors.Is(err, protocol.ErrInvalidMessage) {
			t.Fatalf("EncodeTry(%d, %d) error = %v, want ErrInvalidMessage", coordinates[0], coordinates[1], err)
		}
	}
}

func TestDecodeMessageRejectsInvalidPayload(t *testing.T) {
	if _, err := protocol.DecodeMessage(nil); !errors.Is(err, protocol.ErrInvalidPayload) {
		t.Fatalf("DecodeMessage(nil) error = %v, want ErrInvalidPayload", err)
	}
	if _, err := protocol.DecodeMessage([]byte{0, 0}); !errors.Is(err, protocol.ErrInvalidPayload) {
		t.Fatalf("DecodeMessage(two bytes) error = %v, want ErrInvalidPayload", err)
	}
	if _, err := protocol.DecodeMessage([]byte{1}); !errors.Is(err, protocol.ErrInvalidMessage) {
		t.Fatalf("DecodeMessage(reserved/coordinate invalid) error = %v, want ErrInvalidMessage", err)
	}
}
