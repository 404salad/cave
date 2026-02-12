package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/url"

	_ "modernc.org/sqlite"
	"github.com/gorilla/websocket"
)

type MinimalEvent struct {
	TimeUS int64 `json:"time_us"`
	Commit struct {
		Record struct {
			Text string `json:"text"`
		} `json:"record"`
	} `json:"commit"`
}

func main() {

	db, err := sql.Open("sqlite", "posts.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time_us INTEGER,
			text TEXT
		) STRICT
	`)
	if err != nil {
		log.Fatal(err)
	}

	stmt, err := db.Prepare("INSERT INTO posts(time_us, text) VALUES (?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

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
	defer conn.Close()

	for {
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
