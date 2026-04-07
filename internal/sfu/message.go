package sfu

import "encoding/json"

type Message struct {
	Type     string          `json:"type"` // "join" | "offer" | "answer" | "candidate"
	Room     string          `json:"room"`
	From     string          `json:"from"`
	To       string          `json:"to,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
	ClientID string          `json:"client_id,omitempty"` // для join
}
