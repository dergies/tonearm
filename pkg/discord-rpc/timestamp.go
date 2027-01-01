package discordrpc

import (
	"encoding/json"
	"time"
)

type Timestamp time.Time

func (t Timestamp) MarshalJSON() ([]byte, error) { return json.Marshal(time.Time(t).Unix()) }

type Timestamps struct {
	Start Timestamp `json:"start"`
	End   Timestamp `json:"end"`
}
