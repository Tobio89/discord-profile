package httpAdaptor

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func (h *HttpHandler) Routes() http.Handler {
	mux := chi.NewRouter()

	// who can connect
	mux.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	mux.Use(middleware.Heartbeat("/ping"))

	mux.Post("/validate-token/{token}", h.PostValidateMagicLink)
	mux.Get("/check-token", h.GetCheckJWT)
	mux.Get("/me/profile", h.GetMyProfile)
	mux.Get("/", h.GetRoot)

	return mux
}
