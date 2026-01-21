package repository

import (
	"database/sql"
	"errors"
	"server-hub-api/internal/domain"
)

type UserRepositoryPostgres struct {
	db *sql.DB
}

func NewUserRepositoryPostgres(db *sql.DB) *UserRepositoryPostgres {
	return &UserRepositoryPostgres{db: db}
}

func (ur *UserRepositoryPostgres) Create(user *domain.User) error {
	query := `INSERT INTO users (name, email) VALUES ($1, $2)`
	_, err := ur.db.Exec(query, user.Name, user.Email)
	return err
}

func (ur *UserRepositoryPostgres) FindByID(id int64) (*domain.User, error) {
	query := `SELECT id, name, email FROM users WHERE id = $1`

	var user domain.User
	err := ur.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	return &user, err
}

func (ur *UserRepositoryPostgres) FindAll() ([]domain.User, error) {
	rows, err := ur.db.Query(`SELECT id, name, email FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}
