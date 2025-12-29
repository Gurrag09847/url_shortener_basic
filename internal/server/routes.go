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

	mux.HandleFunc("POST /shorten", s.shortenerHandler.CreateURLHandler)
	mux.HandleFunc("GET /shorten/{short_code}", s.shortenerHandler.GetURLByCodeHandler)
	mux.HandleFunc("PUT /shorten/{short_code}", s.shortenerHandler.UpdateURLHandler)
	mux.HandleFunc("DELETE /shorten/{short_code}", s.shortenerHandler.DeleteURLHandler)
	mux.HandleFunc("GET /shorten/{short_code}/stats", s.shortenerHandler.GetURLStatsHandler)

	return loggingMiddleware(mux)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Request received: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
