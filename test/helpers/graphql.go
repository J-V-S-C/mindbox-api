package helpers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

type GraphQLRequest struct {
	Query  string
	UserID string
}

func GraphQLPost(t *testing.T, router http.Handler, req GraphQLRequest) *httptest.ResponseRecorder {
	t.Helper()
	
	payload := `{"query": "` + req.Query + `"}`
	
	httpReq, _ := http.NewRequest("POST", "/query", bytes.NewBufferString(payload))
	httpReq.Header.Set("Content-Type", "application/json")
	
	if req.UserID != "" {
		httpReq.Header.Set("X-User-Id", req.UserID)
	}
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)
	
	return w
}
