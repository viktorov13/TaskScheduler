package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type signinRequest struct {
	Password string `json:"password"`
}

type signinResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if todoPassword == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		if !validateToken(cookie.Value, todoPassword) {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONWithStatus(w, http.StatusMethodNotAllowed, signinResponse{Error: "method not allowed"})
		return
	}

	if todoPassword == "" {
		writeJSONWithStatus(w, http.StatusBadRequest, signinResponse{Error: "password is not set"})
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONWithStatus(w, http.StatusBadRequest, signinResponse{Error: err.Error()})
		return
	}

	if req.Password != todoPassword {
		writeJSONWithStatus(w, http.StatusBadRequest, signinResponse{Error: "invalid password"})
		return
	}

	token, err := makeToken(todoPassword)
	if err != nil {
		writeJSONWithStatus(w, http.StatusInternalServerError, signinResponse{Error: err.Error()})
		return
	}

	writeJSON(w, signinResponse{Token: token})
}

func makeToken(password string) (string, error) {
	claims := jwt.MapClaims{
		"pass_hash": passwordHash(password),
		"exp":       time.Now().Add(8 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(signingKey(password))
}

func validateToken(tokenString, password string) bool {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return signingKey(password), nil
	})
	if err != nil || !token.Valid {
		return false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}

	passHash, ok := claims["pass_hash"].(string)
	if !ok {
		return false
	}

	return passHash == passwordHash(password)
}

func passwordHash(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func signingKey(password string) []byte {
	sum := sha256.Sum256([]byte(password))
	return sum[:]
}
