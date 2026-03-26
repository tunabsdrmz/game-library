package store

import (
	"context"
	"database/sql"
	"time"
)


type User struct {
	ID string `json:"id" default:"uuid_generate_v4()"`
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	Email string `json:"email"`
	Password string `json:"-"`
	Role string `json:"role" default:"user"`
	CreatedAt time.Time `json:"created_at" default:"now()"`
	UpdatedAt time.Time `json:"updated_at" default:"now()"`
	RefreshToken string `json:"refresh_token"`
}

type UsersStore struct {
	db *sql.DB
}

type GetUserByIdRequest struct {
	ID string `json:"id"`
}

func (s *UsersStore) GetUserByID(ctx context.Context, req GetUserByIdRequest) (User, error) {
	query := `
	SELECT id, first_name, last_name, email, password, role, created_at, updated_at
	FROM users WHERE id = $1
	`
	var user User
	err := s.db.QueryRowContext(ctx, query, req.ID).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return User{}, err
	}

	return user, nil
}


type UpdateUserByIdRequest struct {
	ID string `json:"id"`
	User UpdateUseInput `json:"user"`
}

type UpdateUseInput struct {
	FirstName *string `json:"first_name"`
	LastName *string `json:"last_name"`
	Email *string `json:"email"`
	Password *string `json:"password"`
}
func (s *UsersStore) UpdateUserById(ctx context.Context, req UpdateUserByIdRequest) (User, error) {
	query := `
	UPDATE users
	SET 
	 first_name = COALESCE($1, first_name),
	 last_name = COALESCE($2, last_name),
	 email = COALESCE($3, email),
	 password = COALESCE($4, password),
	 updated_at = NOW()
	WHERE id = $5
	RETURNING id, first_name, last_name, email, password, role, created_at, updated_at
	`
	var updatedUser User
	err := s.db.QueryRowContext(ctx, query, req.User.FirstName, req.User.LastName, req.User.Email, req.User.Password, req.ID).Scan(&updatedUser.ID, &updatedUser.FirstName, &updatedUser.LastName, &updatedUser.Email, &updatedUser.Password, &updatedUser.Role, &updatedUser.CreatedAt, &updatedUser.UpdatedAt)
	if err != nil {
		return User{}, err
	}
	return updatedUser, nil
}

func (s *UsersStore) GetUserByEmail(ctx context.Context, email string) (User, error) {
	query := `
	SELECT id, first_name, last_name, email, password, role, created_at, updated_at
	FROM users WHERE email = $1
	`
	var user User
	err := s.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return User{}, err
	}
	return user, nil
}