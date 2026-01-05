package services

import (
    "database/sql"
    "errors"

	"GoHole/utils"
)

type UserService struct {
    db       *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
    return &UserService{db: db}
}

func (s *UserService) AddUser(username, password string) error {
    hashed := utils.HashPassword(password) // utils.go
    _, err := s.db.Exec("INSERT OR IGNORE INTO users(username, password) VALUES(?, ?)", username, hashed)
    return err
}

func (s *UserService) RemoveUser(username string) error {
    _, err := s.db.Exec("DELETE FROM users WHERE username = ?", username)
    return err
}

func (s *UserService) GetAllUsers() ([]string, error) {
    rows, err := s.db.Query("SELECT username FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    users := []string{}
    for rows.Next() {
        var username string
        rows.Scan(&username)
        users = append(users, username)
    }
    return users, nil
}

func (s *UserService) Authenticate(username, password string) (bool, error) {
    var hash string
    err := s.db.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&hash)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return false, nil
        }
        return false, err
    }

    if utils.CheckPasswordHash(password, hash) {
        return true, nil
    }
    return false, nil
}
