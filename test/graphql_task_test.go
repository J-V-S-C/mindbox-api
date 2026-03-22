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

func TestE2E_GraphQLTasks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := database.ConnectWithDSN(helpers.TestDSN())
	defer db.Close()
	
	router := routes.SetupRouter(db)
	userA := helpers.EnsureTestUser(db)
	userB := helpers.EnsureSecondTestUser(db)

	var roadmapID string
	var categoryID string
	var taskID string

	t.Run("setup roadmap for task tests", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { createRoadmap(input: {name: \"Roadmap para Task\"}) { id } }`,
		}
		w := helpers.GraphQLPost(t, router, req)
		body := w.Body.String()
		start := strings.Index(body, `"id":"`) + 6
		roadmapID = body[start : strings.Index(body[start:], `"`) + start]
	})

	t.Run("setup category for task tests", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { createCategory(input: {name: \"Cat Task\", lifetime: \"7d\", roadmapId: \"` + roadmapID + `\"}) { id } }`,
		}
		w := helpers.GraphQLPost(t, router, req)
		body := w.Body.String()
		start := strings.Index(body, `"id":"`) + 6
		categoryID = body[start : strings.Index(body[start:], `"`) + start]
	})

	t.Run("should create task", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { createTask(input: {name: \"Implementar API\", isDaily: false, categoryId: \"` + categoryID + `\"}) { id name done } }`,
		}
		w := helpers.GraphQLPost(t, router, req)

		body := w.Body.String()
		if w.Code != http.StatusOK || strings.Contains(body, "errors") {
			t.Fatalf("failed: %s", body)
		}
		if !strings.Contains(body, "Implementar API") {
			t.Fatalf("task não retornada: %s", body)
		}
		start := strings.Index(body, `"id":"`) + 6
		taskID = body[start : strings.Index(body[start:], `"`) + start]
	})

	t.Run("should toggle task done", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userA,
			Query:  `mutation { toggleTaskDone(id: \"` + taskID + `\") { id done } }`,
		}
		w := helpers.GraphQLPost(t, router, req)
		body := w.Body.String()

		if w.Code != http.StatusOK || strings.Contains(body, "errors") {
			t.Fatalf("toggle error: %s", body)
		}
	})

	t.Run("should block user B from modifying user A's task", func(t *testing.T) {
		req := helpers.GraphQLRequest{
			UserID: userB,
			Query:  `mutation { toggleTaskDone(id: \"` + taskID + `\") { id done } }`,
		}
		w := helpers.GraphQLPost(t, router, req)
		body := w.Body.String()

		if !strings.Contains(body, "unauthorized") {
			t.Fatalf("expected unauthorized error for User B, got %s", body)
		}
	})
}
