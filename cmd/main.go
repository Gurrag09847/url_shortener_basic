package main

import (
	"log"

	"github.com/Gurrag09847/url_short/internal/database"
	"github.com/Gurrag09847/url_short/internal/server"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	db, err := database.GetDB()
	if err != nil {
		log.Fatal(err)
	}

	db.Exec(`
	CREATE TABLE IF NOT EXISTS urls (

	  id integer not null primary key autoincrement,
	  url TEXT null,
	  short_code varchar(8) not null,
		access_count INT not null default 0,
	  created_at datetime not null default CURRENT_TIMESTAMP,
	  updated_at datetime not null default CURRENT_TIMESTAMP,
	  unique (short_code)
	)
		`)

	defer db.Close()

	server := server.NewServer()

	log.Printf("Server running on %s \n", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

}
