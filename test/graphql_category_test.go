package e2e_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/J-V-S-C/MindBox/test/helpers"
)

func createRoadmapForCategory(t *testing.T) string {
	t.Helper()
	r := helpers.SetupTestRouter()
	body := `{"query":"mutation { createRoadmap(input: {name: \"Roadmap para Category\"}) { id } }"}`
	req, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	resp := w.Body.String()
	start := strings.Index(resp, `"id":"`) + 6
	end := strings.Index(resp[start:], `"`) + start
	if start < 6 || end <= start {
		t.Fatal("não foi possível extrair roadmapId: " + resp)
	}
	return resp[start:end]
}

func TestE2E_GraphQL_CreateCategory(t *testing.T) {
	roadmapID := createRoadmapForCategory(t)

	r := helpers.SetupTestRouter()
	query := `{"query":"mutation { createCategory(input: {name: \"Go\", lifetime: \"30d\", roadmapId: \"` + roadmapID + `\"}) { id name } }"}`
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
	if !strings.Contains(w.Body.String(), "Go") {
		t.Fatalf("categoria não retornada: %s", w.Body.String())
	}
}
