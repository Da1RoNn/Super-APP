package main

import (
	"context"
	"encoding/json"
	"os"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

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

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		log.Printf(
			"%s %s %s",
			r.Method,
			r.URL.Path,
			time.Since(start),
		)
	})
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
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(user.Name) == "" {
		http.Error(w, "Имя обязательно", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(user.Email) == "" {
		http.Error(w, "Электронная почта обязательна", http.StatusBadRequest)
		return
	}

	if !strings.Contains(user.Email, "@") {
		http.Error(w, "Неверный формат электронной почты", http.StatusBadRequest)
		return
	}

	sqlQuery := `
	INSERT INTO users(name, email)
	VALUES ($1, $2)
	RETURNING id, created_at
	`

	err := conn.QueryRow(
		r.Context(),
		sqlQuery,
		user.Name,
		user.Email,
	).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "Электронная почта уже существует", http.StatusConflict)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func getUsers(conn *pgx.Conn, w http.ResponseWriter, r *http.Request) {
	rows, err := conn.Query(r.Context(), `
		SELECT id, name, email, created_at
		FROM users
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User

		if err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.CreatedAt,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func getUser(conn *pgx.Conn, w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var user User

	err = conn.QueryRow(r.Context(), `
		SELECT id, name, email, created_at
		FROM users
		WHERE id = $1
	`, userID).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Пользователь не найден", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func updateUser(conn *pgx.Conn, w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Неверный id", http.StatusBadRequest)
		return
	}

	var user User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	if user.Name == "" {
		http.Error(w, "Имя обязательно", http.StatusBadRequest)
		return
	}

	if user.Email == "" {
		http.Error(w, "Электронная почта обязательна", http.StatusBadRequest)
		return
	}

	if !strings.Contains(user.Email, "@") {
		http.Error(w, "Неверный email", http.StatusBadRequest)
		return
	}

	err = conn.QueryRow(
		r.Context(),
		`
		UPDATE users
		SET name = $1,
			email = $2
		WHERE id = $3
		RETURNING id, name, email, created_at
		`,
		user.Name,
		user.Email,
		userID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Пользователь не найден", http.StatusNotFound)
			return
		}

		if strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "Электронная почта уже существует", http.StatusConflict)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func deleteUser(conn *pgx.Conn, w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID, err := strconv.Atoi(id)

	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	res, err := conn.Exec(r.Context(), `
		DELETE FROM users
		WHERE id = $1
	`, userID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	if res.RowsAffected() == 0 {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			if err := recover(); err != nil {
				log.Println("Ошибка сервера", err)
				http.Error(w, "Произошла ошибка сервера", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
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
	
	if err = createTable(ctx, db); err != nil {
		panic(err)
	}

	r.Route("/users", func(r chi.Router) {

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		getUsers(db, w, r)
	})
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		createUser(db, w, r)
	})
	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		getUser(db, w, r)
	})
	r.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
		updateUser(db, w, r)
	})
	r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleteUser(db, w, r)
	})
	})

	if err := http.ListenAndServe(":6767", r); err != nil {
		panic(err)
	}
}