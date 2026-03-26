package store

import (
	"context"
	"database/sql"
	"fmt"
	"game-library/internal/auth"
)


type AuthStore struct {
	db *sql.DB
}

type RegisterUserRequest struct {
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	Email string `json:"email"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	User User `json:"user"`
}

type LoginUserRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

type LoginUserResponse struct {
	AccessToken string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type LogoutUserRequest struct {
	ID string `json:"id"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (s *AuthStore) persistRefreshToken(ctx context.Context, userID, refresh string) error {
	res, err := s.db.ExecContext(ctx, `
	UPDATE users
	SET refresh_token = $1, updated_at = NOW()
	WHERE id = $2
	`, refresh, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("persist refresh token: expected 1 row updated, got %d", n)
	}
	return nil
}

func (s *AuthStore) Register(ctx context.Context, req RegisterUserRequest) (RegisterUserResponse, error) {
	query := `
	INSERT INTO users (first_name, last_name, email, password)
	VALUES ($1, $2, $3, $4)
	RETURNING id, first_name, last_name, email, password, role, created_at, updated_at
	`
	var user User
	err := s.db.QueryRowContext(ctx, query, req.FirstName, req.LastName, req.Email, req.Password).Scan(
		&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return RegisterUserResponse{}, err
	}
	return RegisterUserResponse{User: user}, nil
}

func (s *AuthStore) Login(ctx context.Context, req LoginUserRequest) (LoginUserResponse, error) {
	query := `
	SELECT id, first_name, last_name, email, password, role, created_at, updated_at
	FROM users WHERE email = $1
	`
	var user User
	err := s.db.QueryRowContext(ctx, query, req.Email).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return LoginUserResponse{}, err
	}
	access, refresh, err := auth.IssueTokenPair(user.ID, user.Role)
	if err != nil {
		return LoginUserResponse{}, err
	}
	if err := s.persistRefreshToken(ctx, user.ID, refresh); err != nil {
		return LoginUserResponse{}, err
	}
	return LoginUserResponse{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *AuthStore) Logout(ctx context.Context, req LogoutUserRequest) error {
	query := `
	UPDATE users
	SET refresh_token = NULL
	WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, query, req.ID)
	if err != nil {
		return err
	}
	return nil
	
}

func (s *AuthStore) RefreshToken(ctx context.Context, req RefreshTokenRequest) (RefreshTokenResponse, error) {
	
	query := `
	SELECT id, first_name, last_name, email, password, role, created_at, updated_at
	FROM users WHERE refresh_token = $1
	`
	var user User
	err := s.db.QueryRowContext(ctx, query, req.RefreshToken).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return RefreshTokenResponse{}, err
	}
	access, refresh, err := auth.IssueTokenPair(user.ID, user.Role)
	if err != nil {
		return RefreshTokenResponse{}, err
	}
	if err := s.persistRefreshToken(ctx, user.ID, refresh); err != nil {
		return RefreshTokenResponse{}, err
	}
	return RefreshTokenResponse{AccessToken: access, RefreshToken: refresh}, nil
}