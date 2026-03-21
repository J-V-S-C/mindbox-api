package e2e_test

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

const defaultTestDSN = "host=localhost user=joao password=123456 dbname=mindbox_test port=5433 sslmode=disable"

func testDSN() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}
	return defaultTestDSN
}

func TestMain(m *testing.M) {
	cleanTestDB()
	os.Exit(m.Run())
}

func cleanTestDB() {
	db, err := sql.Open("postgres", testDSN())
	if err != nil {
		panic("cleanTestDB: " + err.Error())
	}
	defer db.Close()

	if _, err = db.Exec("TRUNCATE TABLE tasks, categories, roadmaps, users CASCADE;"); err != nil {
		panic("cleanTestDB truncate: " + err.Error())
	}
}
