package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Gurrag09847/url_short/internal/database"
	"github.com/Gurrag09847/url_short/internal/shortener"
)

type Server struct {
	shortenerHandler shortener.Handler
}

func NewServer() *http.Server {
	port := os.Getenv("PORT")

	db, err := database.GetDB()

	if err != nil {
		log.Fatal(err)
	}

	newServer := &Server{
		shortenerHandler: shortener.NewHandler(db),
	}

	return &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: newServer.HandleRoutes(),
	}
}
