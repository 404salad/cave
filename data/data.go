package data 

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func Init() *sql.DB {
	db, err := sql.Open("sqlite", "posts.db")
	if err != nil {
		log.Fatal(err)
	}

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

	return db
}

func PrepareInsert(dbConn *sql.DB) *sql.Stmt {
	stmt, err := dbConn.Prepare("INSERT INTO posts(time_us, text) VALUES (?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	return stmt
}
