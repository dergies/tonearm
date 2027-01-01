package discordrpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Client struct {
	conn     transport
	done     chan struct{}
	once     sync.Once
	outgoing chan []byte

	mu            sync.Mutex
	pending       map[string]chan response
	subscriptions map[Event]map[uuid.UUID]Handler
}

// Dial connects to local Discord. ctx bounds discovery and the handshake.
// The caller owns the returned connection and should call Close.
func Dial(ctx context.Context, appID string) (*Client, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var dialer net.Dialer
	var lastErr error
	var dirs []string
	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		dirs = append(dirs, runtimeDir, filepath.Join(runtimeDir, "app", "com.discordapp.Discord"))
	}
	dirs = append(dirs, os.TempDir(), os.Getenv("TMP"), os.Getenv("TEMP"), "/tmp")
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for i := range 10 {
			path := filepath.Join(dir, fmt.Sprintf("discord-ipc-%d", i))
			conn, err := dialer.DialContext(ctx, "unix", path)
			if err == nil {
				return connect(ctx, conn, appID)
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
		}
	}
	return nil, fmt.Errorf("dial Discord: %w", lastErr)
}

func connect(ctx context.Context, conn net.Conn, appID string) (*Client, error) {
	c := &Client{
		conn:          transport{conn},
		done:          make(chan struct{}),
		outgoing:      make(chan []byte),
		pending:       make(map[string]chan response),
		subscriptions: make(map[Event]map[uuid.UUID]Handler),
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	err := c.handshake(appID)
	stop()
	if ctxErr := ctx.Err(); ctxErr != nil {
		err = ctxErr
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	go c.readLoop()
	go c.writeLoop()
	return c, nil
}

func (c *Client) handshake(appID string) error {
	payload, err := json.Marshal(struct {
		Version  int    `json:"v"`
		ClientID string `json:"client_id"`
	}{1, appID})
	if err != nil {
		return err
	}
	if err := c.conn.write(handshake, payload); err != nil {
		return err
	}
	msg, err := c.next()
	if err != nil {
		return err
	}
	if msg.Event == Error {
		return rpcError(msg.Data)
	}
	if msg.Command != Dispatch || msg.Event != Ready {
		return fmt.Errorf("expected Discord READY, got %q", msg.Event)
	}
	return nil
}

func (c *Client) Done() <-chan struct{} { return c.done }

func (c *Client) Close() (err error) {
	c.once.Do(func() {
		close(c.done)
		err = c.conn.Close()
	})
	return err
}

func (c *Client) next() (envelope, error) {
	var msg envelope
	for {
		op, data, err := c.conn.read()
		if err != nil {
			return msg, err
		}
		switch op {
		case frame:
			err = json.Unmarshal(data, &msg)
			return msg, err
		case ping:
			if err := c.conn.write(pong, data); err != nil {
				return msg, err
			}
		case pong:
			continue
		case closeFrame:
			return msg, fmt.Errorf("Discord closed connection: %s", data)
		default:
			return msg, fmt.Errorf("unexpected Discord opcode %d", op)
		}
	}
}

func (c *Client) readLoop() {
	defer c.Close()
	for {
		msg, err := c.next()
		if err != nil {
			return
		}
		if msg.Command == Dispatch && msg.Nonce == "" {
			c.dispatch(msg)
		} else {
			c.resolve(msg)
		}
	}
}

// Keep callers cancellable even if Discord stops reading the socket.
func (c *Client) writeLoop() {
	defer c.Close()
	for {
		select {
		case <-c.done:
			return
		case data := <-c.outgoing:
			if err := c.conn.write(frame, data); err != nil {
				return
			}
		}
	}
}
