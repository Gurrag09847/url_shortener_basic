package server

import (
	"log"
	"net/http"
)

func (s *Server) HandleRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {

		w.Write([]byte("Hello World"))
	})

	mux.HandleFunc("POST /shorten", s.shortenerHandler.CreateURL)
	mux.HandleFunc("GET /shorten/{short_code}", s.shortenerHandler.GetURLByCode)
	mux.HandleFunc("PUT /shorten/{short_code}", s.shortenerHandler.UpdateURL)
	mux.HandleFunc("DELETE /shorten/{short_code}", s.shortenerHandler.DeleteURL)
	mux.HandleFunc("GET /shorten/{short_code}/stats", s.shortenerHandler.GetURLStats)

	return loggingMiddleware(mux)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Request received: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
