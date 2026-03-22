package e2e_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/J-V-S-C/MindBox/infra/http/routes"
	"github.com/J-V-S-C/MindBox/internal/database"
	"github.com/J-V-S-C/MindBox/test/helpers"
	"github.com/gin-gonic/gin"
)

func TestE2E_GraphQLCategories(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := database.ConnectWithDSN(helpers.TestDSN())
	defer db.Close()
	
	router := routes.SetupRouter(db)
	userA := helpers.EnsureTestUser(db)
	userB := helpers.EnsureSecondTestUser(db)

	var roadmapID string
	var categoryID string

	t.Run("should setup a roadmap before testing categories", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { createRoadmap(input: {name: \"Roadmap para Category\"}) { id } }`,
		}
		w := helpers.GraphQLPost(t, router, req)
		body := w.Body.String()
		start := strings.Index(body, `"id":"`) + 6
		if start < 6 {
			t.Fatalf("failed to setup roadmap: %s", body)
		}
		end := strings.Index(body[start:], `"`) + start
		roadmapID = body[start:end]
	})

	t.Run("should create a category", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { createCategory(input: {name: \"Go\", lifetime: \"30d\", roadmapId: \"` + roadmapID + `\"}) { id name } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		if w.Code != http.StatusOK {
			t.Fatalf("esperava 200, recebeu %d", w.Code)
		}
		body := w.Body.String()
		if strings.Contains(body, "errors") || !strings.Contains(body, "Go") {
			t.Fatalf("GraphQL Error or bad response: %s", body)
		}

		start := strings.Index(body, `"id":"`) + 6
		end := strings.Index(body[start:], `"`) + start
		categoryID = body[start:end]
	})

	t.Run("should block user B from accessing user A's category", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userB,
			Query:  `query { category(id: \"` + categoryID + `\") { id name } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		body := w.Body.String()
		if !strings.Contains(body, "unauthorized") {
			t.Fatalf("expected unauthorized error for User B accessing User A category, got %s", body)
		}
	})
}
