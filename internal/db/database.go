package db

/*
	Database Connection Initialization
	Loading Schema
	Provide Global Access to DB
	Database Cleanup
*/

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB(path string) {
    var err error
    DB, err = sql.Open("sqlite3", path)
    if err != nil {
        log.Fatal("Failed to open database:", err)
    }

    if err := DB.Ping(); err != nil {
        log.Fatal("Failed to ping database:", err)
    }
}
