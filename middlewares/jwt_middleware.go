package middlewares

import (
	"context"
	"survey/pkg/auth"
	"net/http"

	usersRepositories "survey/users/repositories"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "user_id"

func JWTMiddleware(userRepo usersRepositories.UserRepository) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            const BEARER_SCHEMA = "Bearer "
            authHeader := r.Header.Get("Authorization")
            if len(authHeader) <= len(BEARER_SCHEMA) {
                http.Error(w, "Unauthorized: Missing Token", http.StatusUnauthorized)
                return
            }
            tokenString := authHeader[len(BEARER_SCHEMA):]
            if tokenString == "" {
                http.Error(w, "Unauthorized: Missing Token", http.StatusUnauthorized)
                return
            }

            token, err := auth.ValidateToken(tokenString)
            if err != nil || !token.Valid {
                http.Error(w, "Unauthorized: Invalid Token", http.StatusUnauthorized)
                return
            }

			claims, ok := token.Claims.(jwt.MapClaims)
            if !ok {
                http.Error(w, "Unauthorized: Invalid Token Claims", http.StatusUnauthorized)
                return
            }

            uidFloat, ok := claims["user_id"].(float64)
            if !ok {
                http.Error(w, "Unauthorized: Invalid user id in token", http.StatusUnauthorized)
                return
            }
            uid := int(uidFloat)

            // Check the user exists and is verified
            user, err := userRepo.GetUserById(uid)

            if err != nil || user.ID == 0 {
                http.Error(w, "Unauthorized: user not found", http.StatusUnauthorized)
                return
            }
            if !user.IsVerified {
                http.Error(w, "Forbidden: email not verified", http.StatusForbidden)
                return
            }

            ctx := context.WithValue(r.Context(), userIDKey, uid)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// GetUserID extracts the authenticated user id from context.
// returns (id, true) when present and valid, otherwise (0, false).
func GetUserID(ctx context.Context) (int, bool) {
    v := ctx.Value(userIDKey)
    if v == nil {
        return 0, false
    }
    id, ok := v.(int)
    return id, ok
}
