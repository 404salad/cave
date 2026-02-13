package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cave/data"
	"github.com/gorilla/websocket"
	_ "modernc.org/sqlite"
)

func websocket_dail() *websocket.Conn {
	u := url.URL{
		Scheme:   "wss",
		Host:     "jetstream1.us-east.bsky.network",
		Path:     "/subscribe",
		RawQuery: "collections=app.bsky.feed.post",
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("Dial error:", err)
	}
	return conn
}

func main() {
	db := data.Init()
	defer db.Close()

	stmt := data.PrepareInsert(db)
	defer stmt.Close()

	conn := websocket_dail()
	defer conn.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("gathering data from the firehose...")
	for {
		select {
		case <-ctx.Done():
			fmt.Print("\nwaiting for a proper shutdown")
			for _ = range 3 {
				time.Sleep(time.Second / 3)
				fmt.Print(".")
			}
			fmt.Println("\nShutting down!")
			return
		default:
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Fatal("Read error:", err)
			}

			var e MinimalEvent
			if err := json.Unmarshal(message, &e); err != nil {
				continue
			}

			if e.Commit.Record.Text == "" {
				continue
			}

			_, err = stmt.Exec(e.TimeUS, e.Commit.Record.Text)
			if err != nil {
				log.Println("Insert error:", err)
			}
		}

	}
}
