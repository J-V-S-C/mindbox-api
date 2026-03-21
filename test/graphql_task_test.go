package e2e_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/J-V-S-C/MindBox/test/helpers"
)

func createCategoryForTask(t *testing.T) string {
	t.Helper()
	r := helpers.SetupTestRouter()

	// 1. Roadmap
	rmBody := `{"query":"mutation { createRoadmap(input: {name: \"Roadmap para Task\"}) { id } }"}`
	req, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(rmBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	resp := w.Body.String()
	start := strings.Index(resp, `"id":"`) + 6
	end := strings.Index(resp[start:], `"`) + start
	if start < 6 || end <= start {
		t.Fatal("não extraiu roadmapId: " + resp)
	}
	roadmapID := resp[start:end]

	// 2. Category
	catBody := `{"query":"mutation { createCategory(input: {name: \"Cat Task\", lifetime: \"7d\", roadmapId: \"` + roadmapID + `\"}) { id } }"}`
	req2, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(catBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	resp2 := w2.Body.String()
	start2 := strings.Index(resp2, `"id":"`) + 6
	end2 := strings.Index(resp2[start2:], `"`) + start2
	if start2 < 6 || end2 <= start2 {
		t.Fatal("não extraiu categoryId: " + resp2)
	}
	return resp2[start2:end2]
}

func TestE2E_GraphQL_CreateTask(t *testing.T) {
	categoryID := createCategoryForTask(t)

	r := helpers.SetupTestRouter()
	query := `{"query":"mutation { createTask(input: {name: \"Implementar API\", isDaily: false, categoryId: \"` + categoryID + `\"}) { id name done } }"}`
	req, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(query))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "errors") {
		t.Fatalf("GraphQL retornou erros: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Implementar API") {
		t.Fatalf("task não retornada: %s", w.Body.String())
	}
}

func TestE2E_GraphQL_ToggleTaskDone(t *testing.T) {
	categoryID := createCategoryForTask(t)

	r := helpers.SetupTestRouter()

	// 1. Cria a Task
	createBody := `{"query":"mutation { createTask(input: {name: \"Daily Habit\", isDaily: true, categoryId: \"` + categoryID + `\"}) { id } }"}`
	req, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(createBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	resp := w.Body.String()
	start := strings.Index(resp, `"id":"`) + 6
	end := strings.Index(resp[start:], `"`) + start
	if start < 6 || end <= start {
		t.Fatal("não extraiu taskId: " + resp)
	}
	taskID := resp[start:end]

	// 2. Toggle Done
	toggleBody := `{"query":"mutation { toggleTaskDone(id: \"` + taskID + `\") { id done } }"}`
	req2, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(toggleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("esperava 200 no toggle, recebeu %d", w2.Code)
	}
	if strings.Contains(w2.Body.String(), "errors") {
		t.Fatalf("GraphQL retornou erros no toggle: %s", w2.Body.String())
	}
}
