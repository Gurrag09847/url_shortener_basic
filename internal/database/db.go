package database

import (
	"database/sql"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func GetDB() (*sql.DB, error) {

	if db != nil {
		return db, nil
	}

	client, err := sql.Open("sqlite3", os.Getenv("DB_PATH"))

	if err != nil {
		return nil, err
	}

	db = client

	return db, nil
}
