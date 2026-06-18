package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func createConnection(ctx context.Context) (*pgx.Conn, error){
	return pgx.Connect(ctx, "postgres://postgres:675389@Localhost:5432/postgres")
}

func createTable(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := conn.Exec(ctx, sqlQuery)

	return err
}

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func createUser(conn *pgx.Conn, w http.ResponseWriter, r *http.Request) {
	var user User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if user.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	if user.Email == "" {
		http.Error(w, "email is required", http.StatusBadRequest)
		return
	}

	if !strings.Contains(user.Email, "@") {
		http.Error(w, "invalid email", http.StatusBadRequest)
		return
	}

	sqlQuery := `
	INSERT INTO users(name, email)
	VALUES ($1, $2)
	RETURNING id
	`

	err := conn.QueryRow(
		r.Context(),
		sqlQuery,
		user.Name,
		user.Email,
	).Scan(&user.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func getUsers(w http.ResponseWriter, r *http.Request) {

}

func getUser(w http.ResponseWriter, r *http.Request) {
	
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	
}

func main() {
	ctx := context.Background()
	
	r := chi.NewRouter()
	
	conn, err := createConnection(ctx)
	if err != nil {
		panic(err)
	}
	
	if err = createTable(ctx, conn); err != nil {
		panic(err)
	}

	r.Route("/users", func(r chi.Router) {

	r.Get("/", getUsers)
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		createUser(conn, w, r)
	})
	r.Get("/{id}", getUser)
	r.Put("/{id}", updateUser)
	r.Delete("/{id}", deleteUser)
	})

	http.ListenAndServe(":6767", r)
}