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

func TestE2E_GraphQLRoadmaps(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := database.ConnectWithDSN(helpers.TestDSN())
	defer db.Close()

	router := routes.SetupRouter(db)
	userA := helpers.EnsureTestUser(db)
	userB := helpers.EnsureSecondTestUser(db)

	var createdRoadmapID string

	t.Run("should create a roadmap for User A", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { createRoadmap(input: {name: \"Backend E2E\", description: \"Testando\"}) { id name } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		if w.Code != http.StatusOK {
			t.Fatalf("esperava 200, recebeu %d", w.Code)
		}
		body := w.Body.String()
		if !strings.Contains(body, "Backend E2E") {
			t.Fatalf("roadmap não retornado: %s", body)
		}

		start := strings.Index(body, `"id":"`) + 6
		end := strings.Index(body[start:], `"`) + start
		createdRoadmapID = body[start:end]
	})

	t.Run("should retrieve roadmaps belonging to User A", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `query { roadmaps(limit: 5, offset: 0) { id name } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		if w.Code != http.StatusOK {
			t.Fatalf("esperava 200, recebeu %d", w.Code)
		}
		if strings.Contains(w.Body.String(), "errors") {
			t.Fatalf("GraphQL retornou erros: %s", w.Body.String())
		}
	})

	t.Run("should deny User B from accessing User A's specific roadmap", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userB,
			Query:  `query { roadmap(id: \"` + createdRoadmapID + `\") { id name } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		body := w.Body.String()
		if !strings.Contains(body, "unauthorized") {
			t.Fatalf("expected unauthorized error for User B, got %s", body)
		}
	})

	t.Run("should deny unauthorized connection without X-User-Id header", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: "",
			Query:  `query { roadmaps(limit: 5, offset: 0) { id name } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized from middleware, got %d. Body: %s", w.Code, w.Body.String())
		}
	})
}
