package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserModel struct {
	db *sql.DB
}

type User struct {
	ID       int    `json:"id" `
	Name     string `json:"name"`
	Email    string `json:"email" `
	Password string `json:"-"`
}

func (m *UserModel) Insert(user *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)`

	// Use ExecContext for inserts, not QueryRowContext
	result, err := m.db.ExecContext(ctx, query, user.Name, user.Email, user.Password)
	if err != nil {
		// This will now give a clear error if the email is already taken
		return err
	}

	// Get the ID of the row that was just inserted
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = int(id)
	return nil
}

func (m *UserModel) GetByEmail(email string) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `SELECT id, name, email, password_hash FROM users WHERE email = $1`
	var user User
	err := m.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return &user, nil
}
func (m *UserModel) GetByID(id int) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `SELECT id, name, email FROM users WHERE id = $1`
	var user User
	err := m.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (u *User) PasswordMatches(plainText string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(plainText))
}
