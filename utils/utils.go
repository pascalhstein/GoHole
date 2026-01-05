package utils

import (
    "golang.org/x/crypto/bcrypt"
    "log"
)

func HashPassword(password string) string {
    hashed, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    if err != nil {
        log.Fatalf("Failed to hash password: %v", err)
    }
    return string(hashed)
}

func CheckPasswordHash(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
