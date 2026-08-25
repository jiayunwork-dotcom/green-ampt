package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func postJSON(t *testing.T, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	return rec
}

func TestInfilEndpoint(t *testing.T) {
	rec := postJSON(t, "/api/infil", map[string]interface{}{
		"ks": 6.94e-6, "psi": 0.11, "dtheta": 0.25, "t": 3600,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["F"] == nil || body["f"] == nil {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestPondEndpoint(t *testing.T) {
	rec := postJSON(t, "/api/pond-time", map[string]interface{}{
		"ks": 6.94e-6, "psi": 0.11, "dtheta": 0.25, "i": 2e-5,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ponded"] != true {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestInvalidParamsReturn400(t *testing.T) {
	rec := postJSON(t, "/api/infil", map[string]interface{}{
		"ks": 0, "psi": 0.11, "dtheta": 0.25, "t": 3600,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/infil", nil)
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestPondedFlagEndpoint(t *testing.T) {
	rec := postJSON(t, "/api/pond-time", map[string]interface{}{
		"ks": 6.94e-6, "psi": 0.11, "dtheta": 0.25, "i": 2e-5, "ponded": true,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
}
