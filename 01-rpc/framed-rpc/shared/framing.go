package shared

import (
	"encoding/binary"
	"io"
)

// WriteFrame writes a length-prefixed message: 4 bytes for length, then the payload.
func WriteFrame(w io.Writer, payload []byte) error {
	length := uint32(len(payload))

	// Write the 4-byte length header first, big-endian byte order.
	if err := binary.Write(w, binary.BigEndian, length); err != nil {
		return err
	}

	// Write the actual payload.
	_, err := w.Write(payload)
	return err
}

// ReadFrame reads a length-prefixed message: reads the 4-byte length,
// then reads that many bytes for the payload.
func ReadFrame(r io.Reader) ([]byte, error) {
	var length uint32
	if err := binary.Read(r, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	payload := make([]byte, length) // allocate a byte slice of exactly the right size
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}

	return payload, nil
}
