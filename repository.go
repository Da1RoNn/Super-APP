package main

import (
	"context"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(u User) (User, error) {
	err := r.db.QueryRow(
		context.Background(),
		`
		INSERT INTO users(name,email) 
		VALUES ($1,$2) 
		RETURNING id, created_at
		`,
		u.Name, u.Email,
	).Scan(&u.ID, &u.CreatedAt)

	return u, err
}

func (r *Repository) GetUsers() ([]User, error) {
	rows, err := r.db.Query(context.Background(),
		`
		SELECT id,name,email,created_at
		FROM users
		`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
		users = append(users, u)
	}

	return users, nil
}

func (r *Repository) GetUser(id int) (User, error) {
	var u User

	err := r.db.QueryRow(context.Background(),
		`SELECT id,name,email,created_at 
		FROM users 
		WHERE id=$1
		`,
		id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)

	return u, err
}

func (r *Repository) UpdateUser(id int, u User) (User, error) {
	err := r.db.QueryRow(context.Background(),
		`UPDATE users 
		SET name=$1,email=$2 
		WHERE id=$3 
		RETURNING id,name,email,created_at
		`,
		u.Name, u.Email, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)

	return u, err
}

func (r *Repository) DeleteUser(id int) error {
	_, err := r.db.Exec(context.Background(),
		`DELETE
		FROM users
		WHERE id=$1
		`,
		 id)
	return err
}