package protocol

import "encoding/json"

// message
// |  X  |  Y  |T/G| R |RESERVED|
// | 7-6 | 5-4 | 3 | 2 | 1 | 0  |
// X : Coordinate X (A, B or C : encoded 1, 2 or 3)
// Y : Coordinate X (1, 2 or 3)
// T/G : Try or Guess (encoded T:0 | G:1)
// R : Result for placing item in cell (encoded : 0 placed | 1 failed)
var message byte

func EncodeMessage(message byte) ([]byte, error) {
	return json.Marshal(message)
}

func DecodeMessage(data []byte) (byte, error) {
	var message byte
	err := json.Unmarshal(data, &message)
	return message, err
}
