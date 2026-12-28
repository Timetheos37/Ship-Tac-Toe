package protocol

import (
	"errors"
)

// Protocol masks select the coordinate, action, result, and reserved fields.
const (
	xMask = byte(0b11 << 6)
	yMask = byte(0b11 << 4)

	typeMask     = byte(1 << 3)
	resultMask   = byte(1 << 2)
	reservedMask = byte(0b11)
)

var (
	// ErrInvalidPayload reports that a network payload does not contain exactly one byte.
	ErrInvalidPayload = errors.New("protocol message must contain exactly one byte")
	// ErrInvalidMessage reports that a byte has invalid coordinates or reserved bits.
	ErrInvalidMessage = errors.New("invalid protocol message")
)

// EncodeMessage validates message and returns it as a one-byte payload.
// The message layout is:
//
//	|  X  |  Y  |T/G| R |RESERVED|
//	| 7-6 | 5-4 | 3 | 2 | 1 | 0  |
//
// X and Y contain the 1-based coordinates encoded on two bits.
// T/G is 0 for Try and 1 for Guess.
// R is 0 for placed and 1 for failed.
func EncodeMessage(message byte) ([]byte, error) {
	if err := ValidateMessage(message); err != nil {
		return nil, err
	}
	return []byte{message}, nil
}

// DecodeMessage decodes and validates a one-byte payload.
func DecodeMessage(data []byte) (byte, error) {
	if len(data) != 1 {
		return 0, ErrInvalidPayload
	}
	if err := ValidateMessage(data[0]); err != nil {
		return 0, err
	}
	return data[0], nil
}

// EncodeTry encodes a Try message for one-based board coordinates.
func EncodeTry(x, y int) (byte, error) {
	return encodeAction(x, y, 0)
}

// EncodeGuess encodes a Guess message for one-based board coordinates.
func EncodeGuess(x, y int) (byte, error) {
	return encodeAction(x, y, typeMask)
}

// EncodeGuessResult encodes a Guess message together with its result bit.
// result is 0 for placed and 1 for failed.
func EncodeGuessResult(x, y int, result byte) (byte, error) {
	if result > 1 {
		return 0, ErrInvalidMessage
	}
	message, err := encodeAction(x, y, typeMask)
	if err != nil {
		return 0, err
	}
	if result == 1 {
		message |= resultMask
	}
	return message, nil
}

// encodeAction encodes x and y with action and validates the resulting byte.
func encodeAction(x, y int, action byte) (byte, error) {
	if x < 1 || x > 3 || y < 1 || y > 3 {
		return 0, ErrInvalidMessage
	}
	message := byte(x)<<6 | byte(y)<<4 | action
	if err := ValidateMessage(message); err != nil {
		return 0, err
	}
	return message, nil
}

// ValidateMessage rejects coordinates outside 1-3 and non-zero reserved bits.
func ValidateMessage(message byte) error {
	x := (message & xMask) >> 6
	y := (message & yMask) >> 4
	if x < 1 || x > 3 || y < 1 || y > 3 {
		return ErrInvalidMessage
	}
	if message&reservedMask != 0 {
		return ErrInvalidMessage
	}
	return nil
}
