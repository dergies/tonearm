package discordrpc

import "encoding/json"

type opcode uint32

const (
	handshake opcode = iota
	frame
	closeFrame
	ping
	pong
)

type envelope struct {
	Command Command         `json:"cmd"`
	Nonce   string          `json:"nonce,omitempty"`
	Event   Event           `json:"evt,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	Args    any             `json:"args,omitempty"`
}
