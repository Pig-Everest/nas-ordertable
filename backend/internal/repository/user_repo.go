package repository

import (
	"database/sql"
	"errors"

	"github.com/nas-ordertable/backend/internal/database"
	"github.com/nas-ordertable/backend/internal/model"
)

func CreateUser(user *model.User) error {
	_, err := database.DB.Exec(
		`INSERT INTO users (id, username, password_hash, display_name, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		user.ID, user.Username, user.PasswordHash, user.DisplayName, user.CreatedAt, user.UpdatedAt,
	)
	return err
}

func GetUserByID(id string) (*model.User, error) {
	user := &model.User{}
	err := database.DB.QueryRow(
		`SELECT id, username, password_hash, display_name, created_at, updated_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.DisplayName, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return user, err
}

func GetUserByUsername(username string) (*model.User, error) {
	user := &model.User{}
	err := database.DB.QueryRow(
		`SELECT id, username, password_hash, display_name, created_at, updated_at FROM users WHERE username = ?`,
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.DisplayName, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return user, err
}

func UpdateUser(user *model.User) error {
	_, err := database.DB.Exec(
		`UPDATE users SET display_name = ?, updated_at = ? WHERE id = ?`,
		user.DisplayName, user.UpdatedAt, user.ID,
	)
	return err
}
