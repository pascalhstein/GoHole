package main

import (
    "net/http"

    "GoHole/services"
)

func AuthMiddleware(userService *services.UserService) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            cookie, err := r.Cookie("session")
            if err != nil || cookie.Value == "" {
                http.Redirect(w, r, "/login.html", http.StatusFound)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func APIAuthMiddleware(userService *services.UserService) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            _, err := r.Cookie("session")
            if err != nil {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

