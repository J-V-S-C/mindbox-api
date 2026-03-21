package e2e_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/J-V-S-C/MindBox/test/helpers"
)

func graphqlPost(t *testing.T, query string) *httptest.ResponseRecorder {
	t.Helper()
	r := helpers.SetupTestRouter()
	req, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(query))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestE2E_GraphQL_CreateRoadmap(t *testing.T) {
	w := graphqlPost(t, `{"query":"mutation { createRoadmap(input: {name: \"Backend E2E\", description: \"Testando\"}) { id name } }"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Backend E2E") {
		t.Fatalf("roadmap não retornado: %s", w.Body.String())
	}
}

func TestE2E_GraphQL_GetRoadmaps(t *testing.T) {
	w := graphqlPost(t, `{"query":"query { roadmaps(limit: 5, offset: 0) { id name } }"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "errors") {
		t.Fatalf("GraphQL retornou erros: %s", w.Body.String())
	}
}
