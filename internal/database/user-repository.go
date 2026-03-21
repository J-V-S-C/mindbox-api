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

func (repository *UserRepository) FindAll(limit int, offset int) ([]*entity.User, error) {
	query := "SELECT id, name, email FROM users LIMIT $1 OFFSET $2"
	rows, err := repository.database.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		var user entity.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	return users, nil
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

func (repository *UserRepository) FindByEmail(email string) (*entity.User, error) {
	query := "SELECT id, name, email, password FROM users WHERE email = $1"
	row := repository.database.QueryRow(query, email)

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

func (repository *UserRepository) Update(id string, name string, email string) (*entity.User, error) {
	query := "UPDATE users SET name = $1, email = $2 WHERE id = $3"
	_, err := repository.database.Exec(query, name, email, id)
	if err != nil {
		return nil, err
	}

	return &entity.User{
		ID:    id,
		Name:  name,
		Email: email,
	}, nil
}

func (repository *UserRepository) Delete(id string) error {
	query := "DELETE FROM users WHERE id = $1"
	_, err := repository.database.Exec(query, id)
	return err
}
