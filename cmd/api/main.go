package main

import (
	"log"
	"net/http"
	"os"

	"my-api/internal/db"
	"my-api/internal/users"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // loads .env into environment variables
	
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is missing")
	}

	pool, err := db.NewPool(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	userRepo := users.Repo{DB: pool}
	userHandler := users.Handler{Repo: userRepo}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("GET /users", userHandler.List)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

