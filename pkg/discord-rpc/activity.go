package discordrpc

import (
	"context"
	"os"
)

type ActivityType int

const (
	Playing ActivityType = iota
	Streaming
	Listening
	Watching
	Custom
	Competing
)

type ActivityEmoji struct {
	Name     string  `json:"name"`
	ID       *string `json:"id,omitempty"`
	Animated *bool   `json:"animated,omitempty"`
}

type ActivityParty struct {
	ID   *string `json:"id,omitempty"`
	Size *int    `json:"size,omitempty"`
}

// ActivityAssets accepts Discord asset keys or external image URLs.
type ActivityAssets struct {
	LargeImage       *string `json:"large_image,omitempty"`
	LargeText        *string `json:"large_text,omitempty"`
	LargeURL         *string `json:"large_url,omitempty"`
	SmallImage       *string `json:"small_image,omitempty"`
	SmallText        *string `json:"small_text,omitempty"`
	SmallURL         *string `json:"small_url,omitempty"`
	InviteCoverImage *string `json:"invite_cover_image,omitempty"`
}

type ActivitySecrets struct {
	Join     *string `json:"join,omitempty"`
	Spectate *string `json:"spectate,omitempty"`
	Match    *string `json:"match,omitempty"`
}

type ActivityFlag uint

const (
	Instance ActivityFlag = 1 << iota
	Join
	Spectate
	JoinRequest
	Sync
	Play
	PartyPrivacyFriends
	PartyPrivacyVoiceChannel
	Embedded
)

type ActivityButton struct {
	Label string `json:"label"` // 1-32 characters
	URL   string `json:"url"`   // 1-512 characters
}

type StatusDisplayType uint

const (
	Name StatusDisplayType = iota
	State
	Details
)

type Activity struct {
	Name              string             `json:"name"`
	Type              ActivityType       `json:"type"`
	URL               string             `json:"url,omitempty"`
	CreatedAt         Timestamp          `json:"created_at,omitzero"`
	Timestamps        *Timestamps        `json:"timestamps,omitempty"`
	ApplicationID     string             `json:"application_id,omitempty"`
	StatusDisplayType *StatusDisplayType `json:"status_display_type,omitempty"`
	Details           *string            `json:"details,omitempty"`
	DetailsURL        *string            `json:"details_url,omitempty"`
	State             *string            `json:"state,omitempty"`
	StateURL          *string            `json:"state_url,omitempty"`
	Emoji             *ActivityEmoji     `json:"emoji,omitempty"`
	Party             *ActivityParty     `json:"party,omitempty"`
	Assets            *ActivityAssets    `json:"assets,omitempty"`
	Secrets           *ActivitySecrets   `json:"secrets,omitempty"`
	Instance          *bool              `json:"instance,omitzero"`
	Flags             *ActivityFlag      `json:"flags,omitempty"`
	Buttons           []ActivityButton   `json:"buttons,omitempty"` // Up to two buttons.
}

// SetActivity updates this process's presence. A nil activity clears it.
func (c *Client) SetActivity(ctx context.Context, a *Activity) error {
	args := struct {
		PID      int       `json:"pid"`
		Activity *Activity `json:"activity,omitempty"`
	}{os.Getpid(), a}
	_, err := c.Command(ctx, SetActivity, args)
	return err
}

func (c *Client) ClearActivity(ctx context.Context) error {
	return c.SetActivity(ctx, nil)
}
