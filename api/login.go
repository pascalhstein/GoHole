package api

import (
    "encoding/json"
    "net/http"
    "GoHole/services"
)

type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Session string `json:"session"`
}

func LoginHandler(userService *services.UserService) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        var body LoginRequest
        if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        ok, err := userService.Authenticate(body.Username, body.Password)
        if err != nil || !ok {
            http.Error(w, "Invalid credentials", http.StatusUnauthorized)
            return
        }

        // Session-Cookie
        cookie := &http.Cookie{
            Name:  "session",
            Value: body.Username,
            Path:  "/",
        }
        http.SetCookie(w, cookie)

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(LoginResponse{
            Session: body.Username,
        })
    }
}
