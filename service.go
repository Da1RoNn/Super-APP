package main

import (
	"fmt"
	"strings"
)

type UserService struct {
	repo *Repository
}

func NewUserService(r *Repository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) CreateUser(u User) (User, error) {

	if strings.TrimSpace(u.Name) == "" {
		return User{}, fmt.Errorf("имя обязательно")
	}

	if strings.TrimSpace(u.Email) == "" {
		return User{}, fmt.Errorf("email обязателен")
	}

	if !strings.Contains(u.Email, "@") {
		return User{}, fmt.Errorf("неверный email")
	}

	return s.repo.CreateUser(u)
}

func (s *UserService) GetUsers() ([]User, error) {
	return s.repo.GetUsers()
}

func (s *UserService) GetUser(id int) (User, error) {
	return s.repo.GetUser(id)
}

func (s *UserService) UpdateUser(id int, u User) (User, error) {

	if strings.TrimSpace(u.Name) == "" {
		return User{}, fmt.Errorf("имя обязательно")
	}

	if strings.TrimSpace(u.Email) == "" {
		return User{}, fmt.Errorf("email обязателен")
	}

	if !strings.Contains(u.Email, "@") {
		return User{}, fmt.Errorf("неверный email")
	}

	return s.repo.UpdateUser(id, u)
}

func (s *UserService) DeleteUser(id int) error {
	return s.repo.DeleteUser(id)
}