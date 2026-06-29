package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func createConnection(ctx context.Context) (*pgx.Conn, error) {
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		log.Fatal("DATABASE_URL не задан")
	}

	return pgx.Connect(ctx, dbURL)
}

func createTable(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(64) NOT NULL,
		email VARCHAR(128) NOT NULL UNIQUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := conn.Exec(ctx, sqlQuery)

	return err
}

func main() {
	ctx := context.Background()

	r := chi.NewRouter()

	r.Use(logger)
	r.Use(recovery)

	db, err := createConnection(ctx)
	if err != nil {
		panic(err)
	}
	defer db.Close(ctx)

	if err := createTable(ctx, db); err != nil {
		panic(err)
	}

	repo := NewRepository(db)
	service := NewUserService(repo)
	handler := NewHandler(service)

	r.Route("/users", func(r chi.Router) {
		r.Get("/", handler.GetUsers)
		r.Post("/", handler.CreateUser)
		r.Get("/{id}", handler.GetUser)
		r.Put("/{id}", handler.UpdateUser)
		r.Delete("/{id}", handler.DeleteUser)
	})

	http.ListenAndServe(":6767", r)
}