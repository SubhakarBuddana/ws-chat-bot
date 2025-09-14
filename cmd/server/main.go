package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	wssrv "github.com/SubhakarBuddana/ws-chat-bot.git/internal/transport/ws"
	"github.com/SubhakarBuddana/ws-chat-bot.git/internal/bot"
)

func main() {
	mux := http.NewServeMux()

	useLLM := os.Getenv("USE_OPENAI") == "1"

	var wsServer *wssrv.Server
	if useLLM {
		replier, err := bot.NewOpenAIReplier(bot.OpenAIOpts{
			// APIKey from env OPENAI_API_KEY
			Model: os.Getenv("OPENAI_MODEL"), // e.g. "gpt-4.1-mini"
		})
		if err != nil {
			log.Fatal(err)
		}
		wsServer = wssrv.NewServerWithReplier(replier)
	} else {
		wsServer = wssrv.NewServer()
	}

	mux.HandleFunc("/ws", wsServer.HandleWS)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	srv := &http.Server{
		Addr:              ":3001",
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Println("Server on http://localhost:3001  (WS: ws://localhost:3001/ws)")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("Shutdown complete")
}
