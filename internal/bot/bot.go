package bot

import (
	"strings"
	"time"
)

type Replier interface {
	GetReply(userText string) string
}

// DefaultReplier is a tiny rule-based bot.
// Swap this for an LLM-backed implementation later.
type DefaultReplier struct{}

func (DefaultReplier) GetReply(userText string) string {
	t := normalize(userText)
	switch {
	case t == "":
		return "Say something and I’ll respond! 🙂"
	case hasAny(t, "hi", "hello", "hey"):
		return "Hello! How can I help today?"
	case hasAny(t, "help", "support"):
		return "Sure—tell me what you’re trying to do."
	case hasAny(t, "time", "date"):
		return "Right now it’s " + time.Now().Format(time.RFC1123)
	default:
		return `You said: "` + userText + `". I’m still learning—want me to look that up?`
	}
}

func normalize(s string) string {
	return strings.TrimSpace(strings.ToLower(s))
}
func hasAny(s string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}
