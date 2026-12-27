package photobooths

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := NewService()
	h := NewHandler(svc)
	r.GET("/api/contact", h.GetContacts)
	r.POST("/api/contact", h.CreateContact)
	r.PUT("/api/contact/:id", h.UpdateContact)
	r.DELETE("/api/contact/:id", h.DeleteContact)
	return r
}

func TestGetContacts_EmptyReturnsJSONArray(t *testing.T) {
	r := setupTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if got := w.Body.String(); got != "[]" {
		t.Fatalf("expected body %q, got %q", "[]", got)
	}
}

func TestCreateContact_ValidPayload(t *testing.T) {
	r := setupTestRouter()

	body := `{"name":"Jane Doe","email":"jane@example.com","phone":"555-123-4567"}`
	req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusCreated, w.Code, w.Body.String())
	}

	var created Customer
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if created.ID != 1 {
		t.Errorf("expected ID 1, got %d", created.ID)
	}
	if created.Name != "Jane Doe" || created.Email != "jane@example.com" || created.Phone != "555-123-4567" {
		t.Errorf("unexpected customer: %+v", created)
	}

	// Verify it appears in GET /api/contact.
	getReq := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
	getW := httptest.NewRecorder()
	r.ServeHTTP(getW, getReq)

	if getW.Code != http.StatusOK {
		t.Fatalf("expected GET status %d, got %d", http.StatusOK, getW.Code)
	}

	var list []Customer
	if err := json.Unmarshal(getW.Body.Bytes(), &list); err != nil {
		t.Fatalf("failed to unmarshal GET response: %v", err)
	}
	if len(list) != 1 || list[0] != created {
		t.Fatalf("expected [%+v], got %+v", created, list)
	}
}

func TestCreateContact_OverwritesClientID(t *testing.T) {
	r := setupTestRouter()

	body := `{"id":42,"name":"Jane Doe","email":"jane@example.com","phone":"555-123-4567"}`
	req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var created Customer
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if created.ID != 1 {
		t.Fatalf("expected server-assigned ID 1, got %d", created.ID)
	}
}

func TestCreateContact_DuplicateEmailOrPhoneReturnsConflict(t *testing.T) {
	r := setupTestRouter()

	initial := `{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`
	req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(initial))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("setup POST failed with status %d", w.Code)
	}

	tests := []struct {
		name      string
		body      string
		wantError string
	}{
		{
			name:      "duplicate email",
			body:      `{"name":"Bob","email":"ALICE@EXAMPLE.COM","phone":"555-0102"}`,
			wantError: ErrDuplicateEmail.Error(),
		},
		{
			name:      "duplicate phone",
			body:      `{"name":"Bob","email":"bob@example.com","phone":"555-0101"}`,
			wantError: ErrDuplicatePhone.Error(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dupReq := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(tc.body))
			dupReq.Header.Set("Content-Type", "application/json")
			dupW := httptest.NewRecorder()
			r.ServeHTTP(dupW, dupReq)

			if dupW.Code != http.StatusConflict {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusConflict, dupW.Code, dupW.Body.String())
			}

			var resp map[string]string
			if err := json.Unmarshal(dupW.Body.Bytes(), &resp); err != nil {
				t.Fatalf("expected JSON error response, got %q: %v", dupW.Body.String(), err)
			}
			if resp["error"] != tc.wantError {
				t.Fatalf("expected error %q, got %q", tc.wantError, resp["error"])
			}
		})
	}
}

func TestCreateContact_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ``},
		{name: "malformed json", body: `{invalid`},
		{name: "empty object", body: `{}`},
		{name: "missing name", body: `{"email":"jane@example.com","phone":"555-123-4567"}`},
		{name: "missing email", body: `{"name":"Jane Doe","phone":"555-123-4567"}`},
		{name: "invalid email format", body: `{"name":"Jane Doe","email":"not-an-email","phone":"555-123-4567"}`},
		{name: "missing phone", body: `{"name":"Jane Doe","email":"jane@example.com"}`},
		{name: "wrong field type", body: `{"name":123,"email":"jane@example.com","phone":"555-123-4567"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := setupTestRouter()

			req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusBadRequest, w.Code, w.Body.String())
			}

			var resp map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("expected JSON error response, got %q: %v", w.Body.String(), err)
			}
			if resp["error"] == "" {
				t.Fatalf("expected non-empty error field, got %v", resp)
			}
		})
	}
}

func TestGetContacts_MultipleCustomersInOrder(t *testing.T) {
	r := setupTestRouter()

	payloads := []string{
		`{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`,
		`{"name":"Bob","email":"bob@example.com","phone":"555-0102"}`,
	}
	for _, p := range payloads {
		req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(p))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("POST failed with status %d", w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var list []Customer
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 customers, got %d", len(list))
	}
	if list[0].ID != 1 || list[0].Name != "Alice" {
		t.Errorf("unexpected first customer: %+v", list[0])
	}
	if list[1].ID != 2 || list[1].Name != "Bob" {
		t.Errorf("unexpected second customer: %+v", list[1])
	}
}

func TestUpdateContact_ValidPayload(t *testing.T) {
	r := setupTestRouter()

	createReq := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(`{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	r.ServeHTTP(createW, createReq)
	if createW.Code != http.StatusCreated {
		t.Fatalf("setup POST failed with status %d", createW.Code)
	}

	updateBody := `{"id":999,"name":"Alice Smith","email":"alice.smith@example.com","phone":"555-9999"}`
	req := httptest.NewRequest(http.MethodPut, "/api/contact/1", bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusOK, w.Code, w.Body.String())
	}

	var updated Customer
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if updated.ID != 1 || updated.Name != "Alice Smith" || updated.Email != "alice.smith@example.com" || updated.Phone != "555-9999" {
		t.Fatalf("unexpected updated customer: %+v", updated)
	}

	// Verify GET reflects the update.
	getReq := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
	getW := httptest.NewRecorder()
	r.ServeHTTP(getW, getReq)
	var list []Customer
	if err := json.Unmarshal(getW.Body.Bytes(), &list); err != nil {
		t.Fatalf("failed to unmarshal GET response: %v", err)
	}
	if len(list) != 1 || list[0] != updated {
		t.Fatalf("expected [%+v], got %+v", updated, list)
	}
}

func TestUpdateContact_InvalidID(t *testing.T) {
	for _, rawID := range []string{"abc", "0", "-5"} {
		t.Run(rawID, func(t *testing.T) {
			r := setupTestRouter()

			body := `{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`
			req := httptest.NewRequest(http.MethodPut, "/api/contact/"+rawID, bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusBadRequest, w.Code, w.Body.String())
			}

			var resp map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("expected JSON error response, got %q: %v", w.Body.String(), err)
			}
			if resp["error"] == "" {
				t.Fatalf("expected non-empty error field, got %v", resp)
			}
		})
	}
}

func TestUpdateContact_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ``},
		{name: "malformed json", body: `{bad`},
		{name: "missing name", body: `{"email":"alice@example.com","phone":"555-0101"}`},
		{name: "invalid email", body: `{"name":"Alice","email":"bad-email","phone":"555-0101"}`},
		{name: "missing phone", body: `{"name":"Alice","email":"alice@example.com"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := setupTestRouter()

			req := httptest.NewRequest(http.MethodPut, "/api/contact/1", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusBadRequest, w.Code, w.Body.String())
			}
		})
	}
}

func TestUpdateContact_NotFound(t *testing.T) {
	r := setupTestRouter()

	body := `{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`
	req := httptest.NewRequest(http.MethodPut, "/api/contact/42", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusNotFound, w.Code, w.Body.String())
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected JSON error response, got %q: %v", w.Body.String(), err)
	}
	if resp["error"] == "" {
		t.Fatalf("expected non-empty error field, got %v", resp)
	}
}

func TestUpdateContact_DuplicateEmailOrPhoneReturnsConflict(t *testing.T) {
	r := setupTestRouter()

	for _, payload := range []string{
		`{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`,
		`{"name":"Bob","email":"bob@example.com","phone":"555-0102"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("setup POST failed with status %d", w.Code)
		}
	}

	tests := []struct {
		name      string
		body      string
		wantError string
	}{
		{
			name:      "duplicate email",
			body:      `{"name":"Bob","email":"alice@example.com","phone":"555-0102"}`,
			wantError: ErrDuplicateEmail.Error(),
		},
		{
			name:      "duplicate phone",
			body:      `{"name":"Bob","email":"bob@example.com","phone":"555-0101"}`,
			wantError: ErrDuplicatePhone.Error(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/api/contact/2", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusConflict {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusConflict, w.Code, w.Body.String())
			}

			var resp map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("expected JSON error response, got %q: %v", w.Body.String(), err)
			}
			if resp["error"] != tc.wantError {
				t.Fatalf("expected error %q, got %q", tc.wantError, resp["error"])
			}
		})
	}
}

func TestUpdateContact_KeepingOwnEmailAndPhoneSucceeds(t *testing.T) {
	r := setupTestRouter()

	req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(`{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("setup POST failed with status %d", w.Code)
	}

	putReq := httptest.NewRequest(http.MethodPut, "/api/contact/1", bytes.NewBufferString(`{"name":"Alice Updated","email":"ALICE@EXAMPLE.COM","phone":"555-0101"}`))
	putReq.Header.Set("Content-Type", "application/json")
	putW := httptest.NewRecorder()
	r.ServeHTTP(putW, putReq)

	if putW.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusOK, putW.Code, putW.Body.String())
	}
}

func TestDeleteContact_Existing(t *testing.T) {
	r := setupTestRouter()

	createReq := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(`{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	r.ServeHTTP(createW, createReq)
	if createW.Code != http.StatusCreated {
		t.Fatalf("setup POST failed with status %d", createW.Code)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/contact/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}
	if w.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %q", w.Body.String())
	}

	// Verify GET returns empty array after delete.
	getReq := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
	getW := httptest.NewRecorder()
	r.ServeHTTP(getW, getReq)
	if got := getW.Body.String(); got != "[]" {
		t.Fatalf("expected body %q, got %q", "[]", got)
	}
}

func TestDeleteContact_InvalidID(t *testing.T) {
	for _, rawID := range []string{"abc", "0", "-1"} {
		t.Run(rawID, func(t *testing.T) {
			r := setupTestRouter()

			req := httptest.NewRequest(http.MethodDelete, "/api/contact/"+rawID, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusBadRequest, w.Code, w.Body.String())
			}
		})
	}
}

func TestDeleteContact_NotFound(t *testing.T) {
	r := setupTestRouter()

	req := httptest.NewRequest(http.MethodDelete, "/api/contact/42", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusNotFound, w.Code, w.Body.String())
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected JSON error response, got %q: %v", w.Body.String(), err)
	}
	if resp["error"] == "" {
		t.Fatalf("expected non-empty error field, got %v", resp)
	}
}
