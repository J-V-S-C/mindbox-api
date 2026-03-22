package helpers

import (
	"database/sql"
	"log"

	"github.com/J-V-S-C/MindBox/internal/database"
	entity "github.com/J-V-S-C/MindBox/internal/entities"
)

func CreateUser(db *sql.DB, email, pass string) string {
	var id string
	err := db.QueryRow("SELECT id FROM users WHERE email = $1", email).Scan(&id)
	if err == nil {
		return id
	}

	userRepo := database.NewUserRepository(db)
	user, err := userRepo.Create(&entity.User{
		Name:     "Test User " + email,
		Email:    email,
		Password: pass,
	})

	if err != nil {
		log.Fatal(err)
	}

	return user.ID
}

func EnsureTestUser(db *sql.DB) string {
	return CreateUser(db, "testuser@example.com", "password")
}

func EnsureSecondTestUser(db *sql.DB) string {
	return CreateUser(db, "user_b@example.com", "password")
}
