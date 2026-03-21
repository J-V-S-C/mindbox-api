package database

import (
	"database/sql"
	"fmt"

	"github.com/J-V-S-C/MindBox/internal/config"
	"github.com/J-V-S-C/MindBox/internal/utils"
)

func Connect() *sql.DB {
	cfg := config.New()
	psqlconn := cfg.GetDSN()
	checkError := utils.CheckError

	db, err := sql.Open("postgres", psqlconn)
	checkError(err)

	err = db.Ping()
	checkError(err)

	fmt.Println("Connected!")
	return db
}

// ConnectWithDSN opens a connection using an explicit DSN string.
// Used by the test suite via TEST_DATABASE_URL so it never touches DB_* env vars.
func ConnectWithDSN(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	utils.CheckError(err)

	err = db.Ping()
	utils.CheckError(err)

	return db
}
