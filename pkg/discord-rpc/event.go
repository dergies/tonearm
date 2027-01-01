package discordrpc

import (
	"encoding/json"

	"github.com/google/uuid"
)

type Event string

const (
	Ready                 Event = "READY"
	Error                 Event = "ERROR"
	CurrentUserUpdate     Event = "CURRENT_USER_UPDATE"
	RelationshipUpdate    Event = "RELATIONSHIP_UPDATE"
	GuildStatus           Event = "GUILD_STATUS"
	GuildCreate           Event = "GUILD_CREATE"
	ChannelCreate         Event = "CHANNEL_CREATE"
	VoiceChannelSelect    Event = "VOICE_CHANNEL_SELECT"
	VoiceStateCreate      Event = "VOICE_STATE_CREATE"
	VoiceStateUpdate      Event = "VOICE_STATE_UPDATE"
	VoiceStateDelete      Event = "VOICE_STATE_DELETE"
	VoiceSettingsUpdate   Event = "VOICE_SETTINGS_UPDATE"
	VoiceConnectionStatus Event = "VOICE_CONNECTION_STATUS"
	SpeakingStart         Event = "SPEAKING_START"
	SpeakingStop          Event = "SPEAKING_STOP"
	MessageCreate         Event = "MESSAGE_CREATE"
	MessageUpdate         Event = "MESSAGE_UPDATE"
	MessageDelete         Event = "MESSAGE_DELETE"
	NotificationCreate    Event = "NOTIFICATION_CREATE"
	ActivityJoin          Event = "ACTIVITY_JOIN"
	ActivitySpectate      Event = "ACTIVITY_SPECTATE"
	ActivityJoinRequest   Event = "ACTIVITY_JOIN_REQUEST"
	ActivityInvite        Event = "ACTIVITY_INVITE"
	EntitlementCreate     Event = "ENTITLEMENT_CREATE"
	EntitlementDelete     Event = "ENTITLEMENT_DELETE"
)

type ReadyPayload struct {
	V      int `json:"v"`
	Config struct {
		CdnHost     string `json:"cdn_host"`
		APIEndpoint string `json:"api_endpoint"`
		Environment string `json:"environment"`
	} `json:"config"`
	User struct {
		ID            string  `json:"id"`
		Username      string  `json:"username"`
		Discriminator string  `json:"discriminator"`
		Avatar        *string `json:"avatar"`
	} `json:"user"`
}

type ErrorData struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Handler func(json.RawMessage)

// Subscribe registers a local handler for events received from Discord.
// Handlers run asynchronously and may overlap.
func (c *Client) Subscribe(event Event, handler Handler) uuid.UUID {
	id := uuid.New()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.subscriptions[event] == nil {
		c.subscriptions[event] = make(map[uuid.UUID]Handler)
	}
	c.subscriptions[event][id] = handler
	return id
}

func (c *Client) Unsubscribe(event Event, id uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.subscriptions[event], id)
}

func (c *Client) dispatch(msg envelope) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, handler := range c.subscriptions[msg.Event] {
		go handler(msg.Data)
	}
}
