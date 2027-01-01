package discordrpc

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
)

type transport struct{ net.Conn }

const maxPayload = 1 << 20

func (c transport) write(op opcode, p []byte) error {
	if len(p) > maxPayload {
		return fmt.Errorf("payload too large")
	}
	buf := make([]byte, 8+len(p))
	binary.LittleEndian.PutUint32(buf[:4], uint32(op))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(p)))
	copy(buf[8:], p)
	if err := c.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	n, err := c.Write(buf)
	if err == nil && n != len(buf) {
		return io.ErrShortWrite
	}
	return err
}

func (c transport) read() (opcode, []byte, error) {
	var header [8]byte
	if _, err := io.ReadFull(c, header[:]); err != nil {
		return 0, nil, err
	}
	op := opcode(binary.LittleEndian.Uint32(header[:4]))
	length := binary.LittleEndian.Uint32(header[4:])
	if length > maxPayload {
		return 0, nil, fmt.Errorf("payload too large")
	}
	payload := make([]byte, length)
	_, err := io.ReadFull(c, payload)
	return op, payload, err
}
