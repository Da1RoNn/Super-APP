# Go Users API

Простой REST API для работы с пользователями на Go + PostgreSQL.

---

## Стек
- Go
- Chi router
- PostgreSQL
- pgx

---

## Запуск

### 1. Создать .env файл

DATABASE_URL=postgres://postgres:password@localhost:5432/postgres

---

### 2. Установить зависимости

go mod tidy

---

### 3. Запустить проект

go run main.go

---

Сервер будет доступен по адресу:

http://localhost:6767

---

## API

### Создать пользователя
POST /users

```json
{
  "name": "Ivan",
  "email": "ivan@mail.ru"
}