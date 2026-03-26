package store

import (
	"context"
	"database/sql"
)

type Storage struct {
	Users interface {
		GetUserByID(ctx context.Context, req GetUserByIdRequest) (User, error)
		UpdateUserById(ctx context.Context, req UpdateUserByIdRequest) (User, error)
		GetUserByEmail(ctx context.Context, email string) (User, error)
	}
	Auth interface {
		Register(ctx context.Context, req RegisterUserRequest) (RegisterUserResponse, error)
		Login(ctx context.Context, req LoginUserRequest) (LoginUserResponse, error)
		Logout(ctx context.Context, req LogoutUserRequest) (error)
		RefreshToken(ctx context.Context, req RefreshTokenRequest) (RefreshTokenResponse, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users: &UsersStore{db: db},
		Auth: &AuthStore{db: db},
	}
}