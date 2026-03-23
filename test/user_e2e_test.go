package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/J-V-S-C/MindBox/infra/http/routes"
	"github.com/J-V-S-C/MindBox/internal/database"
	"github.com/J-V-S-C/MindBox/test/helpers"
	"github.com/gin-gonic/gin"
)

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s_%s@mindbox.com", prefix, time.Now().Format("20060102150405999"))
}

func registerUser(t *testing.T, email, name string) map[string]interface{} {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := database.ConnectWithDSN(helpers.TestDSN())
	defer db.Close()
	r := routes.SetupRouter(db)
	payload, _ := json.Marshal(map[string]string{
		"name":     name,
		"email":    email,
		"password": "test_password_123",
	})
	req, _ := http.NewRequest("POST", "/users/register", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)
	return result
}

func TestE2E_UserREST(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := database.ConnectWithDSN(helpers.TestDSN())
	defer db.Close()
	r := routes.SetupRouter(db)
	var createdUserID string
	var createdUserEmail string

	t.Run("should register user", func(t *testing.T) {
		createdUserEmail = uniqueEmail("register")
		payload, _ := json.Marshal(map[string]string{
			"name":     "João E2E",
			"email":    createdUserEmail,
			"password": "test_password_123",
		})
		req, _ := http.NewRequest("POST", "/users/register", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("esperava 201, recebeu %d: %s", w.Code, w.Body.String())
		}
		
		var result map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &result)
		createdUserID = result["id"].(string)
	})

	t.Run("should reject duplicate email", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]string{"name": "Segundo", "email": createdUserEmail, "password": "abc123abc"})
		req, _ := http.NewRequest("POST", "/users/register", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusConflict {
			t.Fatalf("esperava 409 Conflict, recebeu %d", w.Code)
		}
	})

	t.Run("should login user with correct password", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]string{"email": createdUserEmail, "password": "test_password_123"})
		req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Login realizado com sucesso") {
			t.Fatalf("login falhou, Status %d: %s", w.Code, w.Body.String())
		}

		var result map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &result)
		if result["access_token"] == nil || result["access_token"] == "" {
			t.Fatalf("o token JWT 'access_token' esperado pelo Next.js não foi retornado")
		}
	})

	t.Run("should reject incorrect password", func(t *testing.T) {
		payload, _ := json.Marshal(map[string]string{"email": createdUserEmail, "password": "SENHA_ERRADA"})
		req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperava 401, recebeu %d", w.Code)
		}
	})

	t.Run("should get all users", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/users?limit=10&offset=0", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("esperava 200, recebeu %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("should get user by ID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/users/"+createdUserID, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("esperava 200, recebeu %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("should update user", func(t *testing.T) {
		updatedEmail := uniqueEmail("updated")
		payload, _ := json.Marshal(map[string]string{"name": "Depois", "email": updatedEmail})
		req, _ := http.NewRequest("PUT", "/users/"+createdUserID, bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Depois") {
			t.Fatalf("update falhou, Status %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("should delete user", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/users/"+createdUserID, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Fatalf("esperava 204, recebeu %d", w.Code)
		}

		req2, _ := http.NewRequest("DELETE", "/users/"+createdUserID, nil)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		
		if w2.Code != http.StatusNotFound {
			t.Fatalf("segunda deleção esperava 404, recebeu %d", w2.Code)
		}
	})
}
