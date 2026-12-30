package photobooths

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeService struct {
	nextID    int
	customers []Customer
	err       error
}

func newFakeService() *fakeService {
	return &fakeService{
		nextID:    1,
		customers: []Customer{},
	}
}

func (f *fakeService) CreateCustomer(_ context.Context, c Customer) (Customer, error) {
	if f.err != nil {
		return Customer{}, f.err
	}
	for _, existing := range f.customers {
		if strings.EqualFold(existing.Email, c.Email) {
			return Customer{}, ErrDuplicateEmail
		}
		if existing.Phone == c.Phone {
			return Customer{}, ErrDuplicatePhone
		}
	}
	c.ID = f.nextID
	f.nextID++
	if c.Status == "" {
		c.Status = StatusNew
	}
	f.customers = append(f.customers, c)
	return c, nil
}

func (f *fakeService) GetCustomers(_ context.Context) ([]Customer, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]Customer, len(f.customers))
	copy(out, f.customers)
	return out, nil
}

func (f *fakeService) GetCustomersPaginated(_ context.Context, page, pageSize int) (PaginatedCustomers, error) {
	if f.err != nil {
		return PaginatedCustomers{}, f.err
	}
	total := len(f.customers)
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	// Mirror SQL ORDER BY id DESC.
	desc := make([]Customer, total)
	for i := range f.customers {
		desc[i] = f.customers[total-1-i]
	}
	offset := (page - 1) * pageSize
	if offset >= total {
		return PaginatedCustomers{
			Data:       []Customer{},
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		}, nil
	}
	end := offset + pageSize
	if end > total {
		end = total
	}
	return PaginatedCustomers{
		Data:       desc[offset:end],
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (f *fakeService) UpdateCustomer(_ context.Context, id int, c Customer) (Customer, error) {
	if f.err != nil {
		return Customer{}, f.err
	}
	idx := -1
	for i, existing := range f.customers {
		if existing.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return Customer{}, ErrNotFound
	}
	for _, existing := range f.customers {
		if existing.ID == id {
			continue
		}
		if strings.EqualFold(existing.Email, c.Email) {
			return Customer{}, ErrDuplicateEmail
		}
		if existing.Phone == c.Phone {
			return Customer{}, ErrDuplicatePhone
		}
	}
	c.ID = id
	c.Status = f.customers[idx].Status
	f.customers[idx] = c
	return c, nil
}

func (f *fakeService) UpdateCustomerStatus(_ context.Context, id int, status string) (Customer, error) {
	if f.err != nil {
		return Customer{}, f.err
	}
	for i, existing := range f.customers {
		if existing.ID == id {
			f.customers[i].Status = status
			return f.customers[i], nil
		}
	}
	return Customer{}, ErrNotFound
}

func (f *fakeService) DeleteCustomer(_ context.Context, id int) error {
	if f.err != nil {
		return f.err
	}
	for i, existing := range f.customers {
		if existing.ID == id {
			f.customers = append(f.customers[:i], f.customers[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func setupTestRouter() (*gin.Engine, *fakeService) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := newFakeService()
	h := NewHandler(svc)
	r.GET("/api/contact", h.GetContacts)
	r.POST("/api/contact", h.CreateContact)
	r.PUT("/api/contact/:id", h.UpdateContact)
	r.DELETE("/api/contact/:id", h.DeleteContact)
	r.GET("/api/admin/contacts", h.GetAdminContacts)
	r.PATCH("/api/admin/contacts/:id", h.PatchAdminContactStatus)
	r.DELETE("/api/admin/contacts/:id", h.DeleteContact)
	return r, svc
}

func TestGetContacts_EmptyReturnsJSONArray(t *testing.T) {
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
			r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
			r, _ := setupTestRouter()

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
			r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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
			r, _ := setupTestRouter()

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
	r, _ := setupTestRouter()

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

func TestHandlers_InternalServerError(t *testing.T) {
	validBody := `{"name":"Alice","email":"alice@example.com","phone":"555-0101"}`
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "GET", method: http.MethodGet, path: "/api/contact"},
		{name: "GET admin", method: http.MethodGet, path: "/api/admin/contacts"},
		{name: "PATCH admin status", method: http.MethodPatch, path: "/api/admin/contacts/1", body: `{"status":"confirmed"}`},
		{name: "DELETE admin", method: http.MethodDelete, path: "/api/admin/contacts/1"},
		{name: "POST", method: http.MethodPost, path: "/api/contact", body: validBody},
		{name: "PUT", method: http.MethodPut, path: "/api/contact/1", body: validBody},
		{name: "DELETE", method: http.MethodDelete, path: "/api/contact/1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, svc := setupTestRouter()
			svc.err = errors.New("db down")

			var bodyReader *bytes.Buffer
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			} else {
				bodyReader = &bytes.Buffer{}
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusInternalServerError {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusInternalServerError, w.Code, w.Body.String())
			}
		})
	}
}

func seedCustomers(t *testing.T, svc *fakeService, count int) {
	t.Helper()
	for i := 1; i <= count; i++ {
		_, err := svc.CreateCustomer(context.Background(), Customer{
			Name:  fmt.Sprintf("Customer %d", i),
			Email: fmt.Sprintf("customer%d@example.com", i),
			Phone: fmt.Sprintf("555-000-%04d", i),
		})
		if err != nil {
			t.Fatalf("seed customer %d: %v", i, err)
		}
	}
}

func TestGetAdminContacts_Empty(t *testing.T) {
	r, _ := setupTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/admin/contacts", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusOK, w.Code, w.Body.String())
	}

	var resp PaginatedCustomers
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp.Data == nil || len(resp.Data) != 0 {
		t.Fatalf("expected empty non-nil data array, got %#v", resp.Data)
	}
	if resp.Page != 1 || resp.PageSize != 10 || resp.Total != 0 || resp.TotalPages != 0 {
		t.Fatalf("unexpected pagination metadata: %+v", resp)
	}
}

func TestGetAdminContacts_PaginationAndPageSizes(t *testing.T) {
	r, svc := setupTestRouter()
	seedCustomers(t, svc, 105)

	tests := []struct {
		name           string
		query          string
		wantPage       int
		wantPageSize   int
		wantTotal      int
		wantTotalPages int
		wantLen        int
		wantFirstID    int
		wantLastID     int
	}{
		{
			name:           "defaults",
			query:          "",
			wantPage:       1,
			wantPageSize:   10,
			wantTotal:      105,
			wantTotalPages: 11,
			wantLen:        10,
			wantFirstID:    105,
			wantLastID:     96,
		},
		{
			name:           "page 2 size 10",
			query:          "?page=2&pageSize=10",
			wantPage:       2,
			wantPageSize:   10,
			wantTotal:      105,
			wantTotalPages: 11,
			wantLen:        10,
			wantFirstID:    95,
			wantLastID:     86,
		},
		{
			name:           "last partial page size 10",
			query:          "?page=11&pageSize=10",
			wantPage:       11,
			wantPageSize:   10,
			wantTotal:      105,
			wantTotalPages: 11,
			wantLen:        5,
			wantFirstID:    5,
			wantLastID:     1,
		},
		{
			name:           "page size 20",
			query:          "?page=1&pageSize=20",
			wantPage:       1,
			wantPageSize:   20,
			wantTotal:      105,
			wantTotalPages: 6,
			wantLen:        20,
			wantFirstID:    105,
			wantLastID:     86,
		},
		{
			name:           "page size 50",
			query:          "?page=2&pageSize=50",
			wantPage:       2,
			wantPageSize:   50,
			wantTotal:      105,
			wantTotalPages: 3,
			wantLen:        50,
			wantFirstID:    55,
			wantLastID:     6,
		},
		{
			name:           "page size 100",
			query:          "?page=1&pageSize=100",
			wantPage:       1,
			wantPageSize:   100,
			wantTotal:      105,
			wantTotalPages: 2,
			wantLen:        100,
			wantFirstID:    105,
			wantLastID:     6,
		},
		{
			name:           "out of range page returns empty data",
			query:          "?page=99&pageSize=20",
			wantPage:       99,
			wantPageSize:   20,
			wantTotal:      105,
			wantTotalPages: 6,
			wantLen:        0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/admin/contacts"+tc.query, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusOK, w.Code, w.Body.String())
			}

			var resp PaginatedCustomers
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to unmarshal response: %v", err)
			}
			if resp.Page != tc.wantPage || resp.PageSize != tc.wantPageSize || resp.Total != tc.wantTotal || resp.TotalPages != tc.wantTotalPages {
				t.Fatalf("unexpected metadata: got %+v", resp)
			}
			if resp.Data == nil || len(resp.Data) != tc.wantLen {
				t.Fatalf("expected %d rows, got %d", tc.wantLen, len(resp.Data))
			}
			if tc.wantLen > 0 {
				if resp.Data[0].ID != tc.wantFirstID {
					t.Errorf("expected first ID %d, got %d", tc.wantFirstID, resp.Data[0].ID)
				}
				if resp.Data[len(resp.Data)-1].ID != tc.wantLastID {
					t.Errorf("expected last ID %d, got %d", tc.wantLastID, resp.Data[len(resp.Data)-1].ID)
				}
			}
		})
	}
}

func TestGetAdminContacts_InvalidParams(t *testing.T) {
	queries := []string{
		"?page=0",
		"?page=-1",
		"?page=abc",
		"?pageSize=0",
		"?pageSize=-10",
		"?pageSize=15",
		"?pageSize=25",
		"?pageSize=200",
		"?pageSize=abc",
	}

	for _, q := range queries {
		t.Run(q, func(t *testing.T) {
			r, _ := setupTestRouter()

			req := httptest.NewRequest(http.MethodGet, "/api/admin/contacts"+q, nil)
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

func TestPatchAdminContactStatus_Transitions(t *testing.T) {
	r, svc := setupTestRouter()
	seedCustomers(t, svc, 1)

	for _, nextStatus := range []string{StatusConfirmed, StatusCompleted, StatusNew} {
		t.Run(nextStatus, func(t *testing.T) {
			body := fmt.Sprintf(`{"status":%q}`, nextStatus)
			req := httptest.NewRequest(http.MethodPatch, "/api/admin/contacts/1", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d (body: %s)", http.StatusOK, w.Code, w.Body.String())
			}

			var updated Customer
			if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if updated.Status != nextStatus {
				t.Fatalf("expected status %q, got %q", nextStatus, updated.Status)
			}
		})
	}
}

func TestPatchAdminContactStatus_Errors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
	}{
		{name: "invalid id", path: "/api/admin/contacts/abc", body: `{"status":"confirmed"}`, wantStatus: http.StatusBadRequest},
		{name: "empty object", path: "/api/admin/contacts/1", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "empty status", path: "/api/admin/contacts/1", body: `{"status":""}`, wantStatus: http.StatusBadRequest},
		{name: "invalid status value", path: "/api/admin/contacts/1", body: `{"status":"pending"}`, wantStatus: http.StatusBadRequest},
		{name: "malformed json", path: "/api/admin/contacts/1", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "wrong type", path: "/api/admin/contacts/1", body: `{"status":123}`, wantStatus: http.StatusBadRequest},
		{name: "not found", path: "/api/admin/contacts/42", body: `{"status":"completed"}`, wantStatus: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := setupTestRouter()

			req := httptest.NewRequest(http.MethodPatch, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}

func TestDeleteAdminContact(t *testing.T) {
	r, svc := setupTestRouter()
	seedCustomers(t, svc, 2)

	req := httptest.NewRequest(http.MethodDelete, "/api/admin/contacts/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d (body: %s)", http.StatusNoContent, w.Code, w.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/admin/contacts", nil)
	getW := httptest.NewRecorder()
	r.ServeHTTP(getW, getReq)
	var resp PaginatedCustomers
	if err := json.Unmarshal(getW.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal GET response: %v", err)
	}
	if resp.Total != 1 || len(resp.Data) != 1 || resp.Data[0].ID != 2 {
		t.Fatalf("expected only customer 2 remaining, got %+v", resp)
	}
}
