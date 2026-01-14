package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/godofredonahburgos/go-auth-api/internal/auth"
	"github.com/godofredonahburgos/go-auth-api/internal/db"
)

func main() {

	database, err := db.NewSQLite()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	repo := auth.NewRepository(database)
	service := auth.NewService(repo)
	handler := auth.NewHandler(service)

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		// Permite todos los orígenes (para desarrollo)
		AllowedOrigins:   []string{"*"}, // O específicos: []string{"http://localhost:3000"}
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true, // Si usas cookies o auth
		MaxAge:           300,  // Cache de preflight requests
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Post("/auth/register", handler.Register)
	r.Post("/auth/login", handler.Login)

	r.With(auth.JWT).Get("/me", handler.Me)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
