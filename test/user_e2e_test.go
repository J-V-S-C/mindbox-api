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

	"github.com/J-V-S-C/MindBox/test/helpers"
)

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s_%s@mindbox.com", prefix, time.Now().Format("20060102150405999"))
}

// registerUser é um helper interno para criar um usuário e retornar o body JSON decodificado.
func registerUser(t *testing.T, email, name string) map[string]interface{} {
	t.Helper()
	r := helpers.SetupTestRouter()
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

// ─── Register ──────────────────────────────────────────────────────────────

func TestE2E_RegisterUser(t *testing.T) {
	r := helpers.SetupTestRouter()

	payload, _ := json.Marshal(map[string]string{
		"name":     "João E2E",
		"email":    uniqueEmail("register"),
		"password": "test_password_123",
	})
	req, _ := http.NewRequest("POST", "/users/register", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("esperava 201, recebeu %d: %s", w.Code, w.Body.String())
	}
}

func TestE2E_RegisterUser_DuplicateEmail(t *testing.T) {
	email := uniqueEmail("dup")
	registerUser(t, email, "Primeiro")

	r := helpers.SetupTestRouter()
	payload, _ := json.Marshal(map[string]string{"name": "Segundo", "email": email, "password": "abc123abc"})
	req, _ := http.NewRequest("POST", "/users/register", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("esperava 409 Conflict, recebeu %d", w.Code)
	}
}

// ─── Login ──────────────────────────────────────────────────────────────────

func TestE2E_LoginUser(t *testing.T) {
	email := uniqueEmail("login")
	registerUser(t, email, "João Login")

	r := helpers.SetupTestRouter()
	payload, _ := json.Marshal(map[string]string{"email": email, "password": "test_password_123"})
	req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Login realizado com sucesso") {
		t.Fatalf("body inesperado: %s", w.Body.String())
	}
}

func TestE2E_LoginUser_WrongPassword(t *testing.T) {
	email := uniqueEmail("wrongpwd")
	registerUser(t, email, "Teste Senha")

	r := helpers.SetupTestRouter()
	payload, _ := json.Marshal(map[string]string{"email": email, "password": "SENHA_ERRADA"})
	req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401, recebeu %d", w.Code)
	}
}

// ─── GetAll / GetByID ───────────────────────────────────────────────────────

func TestE2E_GetAllUsers(t *testing.T) {
	registerUser(t, uniqueEmail("getall"), "GetAll Test")

	r := helpers.SetupTestRouter()
	req, _ := http.NewRequest("GET", "/users?limit=10&offset=0", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d: %s", w.Code, w.Body.String())
	}
}

func TestE2E_GetUserByID(t *testing.T) {
	email := uniqueEmail("getbyid")
	created := registerUser(t, email, "GetByID Test")
	id, ok := created["id"].(string)
	if !ok || id == "" {
		t.Fatal("não foi possível extrair o ID do usuário criado")
	}

	r := helpers.SetupTestRouter()
	req, _ := http.NewRequest("GET", "/users/"+id, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d: %s", w.Code, w.Body.String())
	}
}

// ─── Update ─────────────────────────────────────────────────────────────────

func TestE2E_UpdateUser(t *testing.T) {
	email := uniqueEmail("update")
	created := registerUser(t, email, "Antes")
	id, ok := created["id"].(string)
	if !ok || id == "" {
		t.Fatal("não foi possível extrair o ID")
	}

	r := helpers.SetupTestRouter()
	payload, _ := json.Marshal(map[string]string{"name": "Depois", "email": uniqueEmail("updated")})
	req, _ := http.NewRequest("PUT", "/users/"+id, bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Depois") {
		t.Fatalf("nome não foi atualizado: %s", w.Body.String())
	}
}

// ─── Delete ─────────────────────────────────────────────────────────────────

func TestE2E_DeleteUser(t *testing.T) {
	email := uniqueEmail("delete")
	created := registerUser(t, email, "Para Deletar")
	id, ok := created["id"].(string)
	if !ok || id == "" {
		t.Fatal("não foi possível extrair o ID")
	}

	r := helpers.SetupTestRouter()
	req, _ := http.NewRequest("DELETE", "/users/"+id, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("esperava 204, recebeu %d", w.Code)
	}

	// Segunda deleção deve retornar 404
	req2, _ := http.NewRequest("DELETE", "/users/"+id, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusNotFound {
		t.Fatalf("segunda deleção esperava 404, recebeu %d", w2.Code)
	}
}
