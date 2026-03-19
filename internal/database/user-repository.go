package database

import (
	"database/sql"

	entity "github.com/J-V-S-C/MindBox/internal/entities"
	"github.com/google/uuid"
)

type UserRepository struct {
	database *sql.DB
}

func NewUserRepository(database *sql.DB) *UserRepository {
	return &UserRepository{database: database}
}

func (repository *UserRepository) Create(user *entity.User) (*entity.User, error) {
	id := uuid.New().String()

	query := "INSERT INTO users (id, name, email, password) VALUES ($1, $2, $3, $4)"
	_, err := repository.database.Exec(query, id, user.Name, user.Email, user.Password)
	if err != nil {
		return nil, err
	}

	user.ID = id
	return user, nil
}

func (repository *UserRepository) FindByEmail(email string) (*entity.User, error) {
	query := "SELECT id, name, email, password FROM users WHERE email = $1"
	row := repository.database.QueryRow(query, email)

	var user entity.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Return nil quando não encontra
		}
		return nil, err
	}

	return &user, nil
}

func (repository *UserRepository) FindByID(id string) (*entity.User, error) {
	query := "SELECT id, name, email, password FROM users WHERE id = $1"
	row := repository.database.QueryRow(query, id)

	var user entity.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}