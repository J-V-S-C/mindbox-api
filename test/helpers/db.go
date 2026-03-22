package helpers

import (
	"os"
)

// TestDSN provides the test connection string
func TestDSN() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}
	return "host=localhost user=joao password=123456 dbname=mindbox_test port=5433 sslmode=disable"
}
