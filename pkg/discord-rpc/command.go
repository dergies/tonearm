package discordrpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net"

	"github.com/google/uuid"
)

type Command string

const (
	Dispatch                Command = "DISPATCH"
	SetActivity             Command = "SET_ACTIVITY"
	Authorize               Command = "AUTHORIZE"
	GetGuild                Command = "GET_GUILD"
	GetGuilds               Command = "GET_GUILDS"
	GetChannel              Command = "GET_CHANNEL"
	GetChannels             Command = "GET_CHANNELS"
	Subscribe               Command = "SUBSCRIBE"
	Unsubscribe             Command = "UNSUBSCRIBE"
	SetUserVoiceSettings    Command = "SET_USER_VOICE_SETTINGS"
	SelectVoiceChannel      Command = "SELECT_VOICE_CHANNEL"
	GetSelectedVoiceChannel Command = "GET_SELECTED_VOICE_CHANNEL"
	SelectTextChannel       Command = "SELECT_TEXT_CHANNEL"
	GetVoiceSettings        Command = "GET_VOICE_SETTINGS"
	SetVoiceSettings        Command = "SET_VOICE_SETTINGS"
	SetCertifiedDevices     Command = "SET_CERTIFIED_DEVICES"
	SendActivityJoinInvite  Command = "SEND_ACTIVITY_JOIN_INVITE"
	CloseActivityRequest    Command = "CLOSE_ACTIVITY_REQUEST"
)

type response struct {
	data json.RawMessage
	err  error
}

func rpcError(data json.RawMessage) error {
	var detail ErrorData
	if err := json.Unmarshal(data, &detail); err != nil {
		return err
	}
	return fmt.Errorf("Discord RPC error %d: %s", detail.Code, detail.Message)
}

// Command waits for the matching reply, cancellation, or disconnection.
func (c *Client) Command(ctx context.Context, cmd Command, args any) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	nonce := uuid.NewString()
	data, err := json.Marshal(envelope{Command: cmd, Nonce: nonce, Args: args})
	if err != nil {
		return nil, err
	}
	if len(data) > maxPayload {
		return nil, fmt.Errorf("payload too large")
	}
	// A late reply must never block the reader when the caller cancels.
	ch := make(chan response, 1)
	c.mu.Lock()
	c.pending[nonce] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, nonce)
		c.mu.Unlock()
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.done:
		return nil, net.ErrClosed
	case c.outgoing <- data:
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.done:
		return nil, net.ErrClosed
	case res := <-ch:
		return res.data, res.err
	}
}

func (c *Client) resolve(msg envelope) {
	c.mu.Lock()
	ch := c.pending[msg.Nonce]
	delete(c.pending, msg.Nonce)
	c.mu.Unlock()
	if ch == nil {
		return
	}
	if msg.Event == Error {
		ch <- response{err: rpcError(msg.Data)}
		return
	}
	ch <- response{data: msg.Data}
}
