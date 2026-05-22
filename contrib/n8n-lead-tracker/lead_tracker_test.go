package leadtracker_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	leadtracker "github.com/bearer/bearer/contrib/n8n-lead-tracker"
)

// mockN8NServer creates a test HTTP server that simulates the n8n webhook.
func mockN8NServer(t *testing.T, statusCode int, response interface{}) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(response)
	}))
}

func newTestClient(serverURL string) *leadtracker.Client {
	cfg := leadtracker.DefaultConfig(serverURL)
	cfg.WebhookPath = "/"
	cfg.UpdatePath = "/"
	return leadtracker.NewClient(cfg)
}

// ---------------------------------------------------------------------------
// SubmitLead tests
// ---------------------------------------------------------------------------

func TestSubmitLead_Success(t *testing.T) {
	srv := mockN8NServer(t, http.StatusCreated, leadtracker.WebhookResponse{
		Success: true,
		LeadID:  "LEAD-123",
		Message: "Lead başarıyla kaydedildi",
	})
	defer srv.Close()

	client := newTestClient(srv.URL)
	resp, err := client.SubmitLead(&leadtracker.Lead{
		Name:    "Ahmet Yılmaz",
		Email:   "ahmet@example.com",
		Company: "Örnek A.Ş.",
		Source:  "Web Formu",
	})

	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if !resp.Success {
		t.Errorf("başarı beklendi, false döndü")
	}
	if resp.LeadID != "LEAD-123" {
		t.Errorf("lead ID beklendi LEAD-123, alındı %s", resp.LeadID)
	}
}

func TestSubmitLead_MissingName(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.SubmitLead(&leadtracker.Lead{
		Email: "test@example.com",
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
	if !strings.Contains(err.Error(), "name") {
		t.Errorf("hata mesajında 'name' beklendi, alındı: %v", err)
	}
}

func TestSubmitLead_MissingEmail(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.SubmitLead(&leadtracker.Lead{
		Name: "Test Kullanıcı",
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
	if !strings.Contains(err.Error(), "email") {
		t.Errorf("hata mesajında 'email' beklendi, alındı: %v", err)
	}
}

func TestSubmitLead_InvalidEmail(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.SubmitLead(&leadtracker.Lead{
		Name:  "Test Kullanıcı",
		Email: "gecersiz-email",
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
}

func TestSubmitLead_InvalidPhone(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.SubmitLead(&leadtracker.Lead{
		Name:  "Test Kullanıcı",
		Email: "test@example.com",
		Phone: "abc-not-a-phone",
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
}

func TestSubmitLead_NegativeDealValue(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.SubmitLead(&leadtracker.Lead{
		Name:      "Test Kullanıcı",
		Email:     "test@example.com",
		DealValue: -500,
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
}

func TestSubmitLead_InvalidStatus(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.SubmitLead(&leadtracker.Lead{
		Name:   "Test Kullanıcı",
		Email:  "test@example.com",
		Status: "GecersizDurum",
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
}

func TestSubmitLead_DefaultsApplied(t *testing.T) {
	srv := mockN8NServer(t, http.StatusCreated, leadtracker.WebhookResponse{
		Success: true,
		LeadID:  "LEAD-456",
		Message: "ok",
	})
	defer srv.Close()

	cfg := leadtracker.DefaultConfig(srv.URL)
	cfg.WebhookPath = "/"
	cfg.DefaultSource = "LinkedIn"
	cfg.DefaultPriority = leadtracker.PriorityHigh
	cfg.DefaultAssignedTo = "Satış Ekibi"
	client := leadtracker.NewClient(cfg)

	resp, err := client.SubmitLead(&leadtracker.Lead{
		Name:  "  Mehmet Demir  ", // whitespace should be trimmed
		Email: "MEHMET@EXAMPLE.COM", // should be lowercased
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if !resp.Success {
		t.Error("başarı beklendi")
	}
}

// ---------------------------------------------------------------------------
// UpdateLead tests
// ---------------------------------------------------------------------------

func TestUpdateLead_Success(t *testing.T) {
	srv := mockN8NServer(t, http.StatusOK, leadtracker.WebhookResponse{
		Success: true,
		LeadID:  "LEAD-789",
		Message: "Lead güncellendi",
	})
	defer srv.Close()

	client := newTestClient(srv.URL)
	resp, err := client.UpdateLead(&leadtracker.LeadUpdateRequest{
		ID:     "LEAD-789",
		Status: leadtracker.StatusContacted,
		Notes:  "Müşteriyle görüşüldü",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if !resp.Success {
		t.Error("başarı beklendi")
	}
}

func TestUpdateLead_MissingID(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	_, err := client.UpdateLead(&leadtracker.LeadUpdateRequest{
		Status: leadtracker.StatusWon,
	})
	if err == nil {
		t.Fatal("hata beklendi ama nil döndü")
	}
}

// ---------------------------------------------------------------------------
// HTTP Handler tests
// ---------------------------------------------------------------------------

func TestHTTPHandler_PostLead(t *testing.T) {
	n8nSrv := mockN8NServer(t, http.StatusCreated, leadtracker.WebhookResponse{
		Success: true,
		LeadID:  "LEAD-HTTP-001",
		Message: "ok",
	})
	defer n8nSrv.Close()

	client := newTestClient(n8nSrv.URL)
	handler := client.HTTPHandler()

	body := `{"name":"Ali Veli","email":"ali@example.com","company":"Test Ltd."}`
	req := httptest.NewRequest(http.MethodPost, "/leads", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("HTTP 201 beklendi, alındı %d — body: %s", w.Code, w.Body.String())
	}
}

func TestHTTPHandler_PostLead_InvalidJSON(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	handler := client.HTTPHandler()

	req := httptest.NewRequest(http.MethodPost, "/leads", strings.NewReader("{invalid json}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("HTTP 400 beklendi, alındı %d", w.Code)
	}
}

func TestHTTPHandler_PostLead_ValidationError(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	handler := client.HTTPHandler()

	body := `{"name":"","email":"gecersiz"}`
	req := httptest.NewRequest(http.MethodPost, "/leads", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("HTTP 422 beklendi, alındı %d", w.Code)
	}
}

func TestHTTPHandler_MethodNotAllowed(t *testing.T) {
	client := newTestClient("http://localhost:9999")
	handler := client.HTTPHandler()

	req := httptest.NewRequest(http.MethodGet, "/leads", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("HTTP 405 beklendi, alındı %d", w.Code)
	}
}

func TestHTTPHandler_PatchLead(t *testing.T) {
	n8nSrv := mockN8NServer(t, http.StatusOK, leadtracker.WebhookResponse{
		Success: true,
		LeadID:  "LEAD-PATCH-001",
		Message: "güncellendi",
	})
	defer n8nSrv.Close()

	client := newTestClient(n8nSrv.URL)
	handler := client.HTTPHandler()

	body := `{"status":"Kazanıldı","dealValue":50000}`
	req := httptest.NewRequest(http.MethodPatch, "/leads/LEAD-PATCH-001", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HTTP 200 beklendi, alındı %d — body: %s", w.Code, w.Body.String())
	}
}
