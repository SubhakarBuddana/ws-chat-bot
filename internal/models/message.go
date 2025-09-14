package models

// Roles
const (
	RoleUser = "user"
	RoleBot  = "bot"
)

// Message is the shared payload shape with the client.
type Message struct {
	ID   string `json:"id"`
	Role string `json:"role"` // "user" | "bot"
	Text string `json:"text"`
	TS   int64  `json:"ts"`
}
