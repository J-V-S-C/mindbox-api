package e2e_test

import (
	"database/sql"
	"os"
	"testing"

	"github.com/J-V-S-C/MindBox/test/helpers"
	_ "github.com/lib/pq"
)

func TestMain(m *testing.M) {
	cleanTestDB()
	os.Exit(m.Run())
}

func cleanTestDB() {
	db, err := sql.Open("postgres", helpers.TestDSN())
	if err != nil {
		panic("cleanTestDB: " + err.Error())
	}
	defer db.Close()

	if _, err = db.Exec("TRUNCATE TABLE tasks, categories, roadmaps, users CASCADE;"); err != nil {
		panic("cleanTestDB truncate: " + err.Error())
	}
}
