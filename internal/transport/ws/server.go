package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"github.com/SubhakarBuddana/ws-chat-bot.git/internal/bot"
	"github.com/SubhakarBuddana/ws-chat-bot.git/internal/models"
	"github.com/SubhakarBuddana/ws-chat-bot.git/internal/util"
)

type Server struct {
	upgrader websocket.Upgrader
	reply    bot.Replier
}

// Default constructor (rule-based bot)
func NewServer() *Server {
	return &Server{
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool { return true }, // tighten in prod
		},
		reply: bot.DefaultReplier{},
	}
}

// LLM-injected constructor
func NewServerWithReplier(r bot.Replier) *Server {
	s := NewServer()
	s.reply = r
	return s
}

func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}
	defer conn.Close()

	hello := models.Message{
		ID:   util.NewID(),
		Role: models.RoleBot,
		Text: "Hey! I’m your Go WebSocket assistant. Ask me anything. 🤖",
		TS:   time.Now().UnixMilli(),
	}
	if err := conn.WriteJSON(hello); err != nil {
		log.Println("write greet:", err)
		return
	}

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure) {
				log.Println("client closed:", err)
			} else {
				log.Println("read error:", err)
			}
			return
		}
		if mt != websocket.TextMessage {
			continue
		}

		var userMsg models.Message
		if err := json.Unmarshal(data, &userMsg); err != nil {
			log.Println("bad json:", err)
			continue
		}

		reply := models.Message{
			ID:   util.NewID(),
			Role: models.RoleBot,
			Text: s.reply.GetReply(userMsg.Text),
			TS:   time.Now().UnixMilli(),
		}
		if err := conn.WriteJSON(reply); err != nil {
			log.Println("write reply:", err)
			return
		}
	}
}
