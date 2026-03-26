package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"game-library/internal/auth"
	"game-library/internal/store"
	"game-library/internal/utils"
)

// Common role values (must match DB / JWT role claim).
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type userCtxKey struct{}

// UserFromContext returns the user set by AuthToken, if present.
func UserFromContext(ctx context.Context) (store.User, bool) {
	u, ok := ctx.Value(userCtxKey{}).(store.User)
	return u, ok
}

func contextWithUser(ctx context.Context, u store.User) context.Context {
	return context.WithValue(ctx, userCtxKey{}, u)
}

func bearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is missing")
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("authorization header is malformed")
	}
	return parts[1], nil
}

// AuthToken validates the access JWT, loads the user from the DB, and attaches store.User to the request context.
func AuthToken(s store.Storage) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, err := bearerToken(r.Header.Get("Authorization"))
			if err != nil {
				utils.UnauthorizedErrorResponse(w, r, err)
				return
			}
			claims, err := auth.ValidateAccessToken(raw)
			if err != nil {
				utils.UnauthorizedErrorResponse(w, r, err)
				return
			}
			user, err := s.Users.GetUserByID(r.Context(), store.GetUserByIdRequest{ID: claims.UserID})
			if err != nil {
				utils.UnauthorizedErrorResponse(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(contextWithUser(r.Context(), user)))
		})
	}
}

// RequireRole allows only requests whose authenticated user has one of the given roles. Use after AuthToken.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFromContext(r.Context())
			if !ok {
				utils.UnauthorizedErrorResponse(w, r, fmt.Errorf("user not in context"))
				return
			}
			if _, ok := allowed[u.Role]; !ok {
				utils.ForbiddenResponse(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
