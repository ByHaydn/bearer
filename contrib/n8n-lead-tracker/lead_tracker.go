// Package leadtracker provides a Go HTTP server that acts as a bridge
// between your application and the n8n lead tracking workflow.
// It validates, enriches, and forwards lead data to the n8n webhook endpoint.
package leadtracker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

// LeadStatus represents the current stage of a lead in the CRM pipeline.
type LeadStatus string

const (
	StatusNew        LeadStatus = "Yeni"
	StatusContacted  LeadStatus = "İletişime Geçildi"
	StatusQualified  LeadStatus = "Nitelikli"
	StatusProposed   LeadStatus = "Teklif Verildi"
	StatusNegotiate  LeadStatus = "Müzakere"
	StatusWon        LeadStatus = "Kazanıldı"
	StatusLost       LeadStatus = "Kaybedildi"
	StatusOnHold     LeadStatus = "Beklemede"
)

// LeadPriority represents the urgency level of a lead.
type LeadPriority string

const (
	PriorityHigh   LeadPriority = "Yüksek"
	PriorityMedium LeadPriority = "Orta"
	PriorityLow    LeadPriority = "Düşük"
)

// Lead represents a sales lead in the CRM system.
type Lead struct {
	// Required fields
	Name  string `json:"name"`
	Email string `json:"email"`

	// Optional contact info
	Phone   string `json:"phone,omitempty"`
	Company string `json:"company,omitempty"`

	// CRM metadata
	Source     string       `json:"source,omitempty"`
	Status     LeadStatus   `json:"status,omitempty"`
	Priority   LeadPriority `json:"priority,omitempty"`
	AssignedTo string       `json:"assignedTo,omitempty"`

	// Deal info
	DealValue float64  `json:"dealValue,omitempty"`
	Tags      []string `json:"tags,omitempty"`

	// Notes and scheduling
	Notes          string `json:"notes,omitempty"`
	FollowUpDate   string `json:"followUpDate,omitempty"` // RFC3339 or YYYY-MM-DD
}

// LeadUpdateRequest is used to update an existing lead's status or metadata.
type LeadUpdateRequest struct {
	ID           string       `json:"id"`
	Status       LeadStatus   `json:"status,omitempty"`
	Notes        string       `json:"notes,omitempty"`
	AssignedTo   string       `json:"assignedTo,omitempty"`
	FollowUpDate string       `json:"followUpDate,omitempty"`
	DealValue    float64      `json:"dealValue,omitempty"`
}

// WebhookResponse is the response returned by the n8n webhook.
type WebhookResponse struct {
	Success   bool   `json:"success"`
	LeadID    string `json:"leadId"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// ValidationError holds field-level validation errors.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a collection of validation errors.
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	msgs := make([]string, len(ve))
	for i, e := range ve {
		msgs[i] = fmt.Sprintf("%s: %s", e.Field, e.Message)
	}
	return strings.Join(msgs, "; ")
}

// Config holds the configuration for the LeadTracker client.
type Config struct {
	// N8NBaseURL is the base URL of your n8n instance (e.g. "https://n8n.example.com")
	N8NBaseURL string

	// WebhookPath is the path for the new lead webhook (default: "/webhook/lead-webhook")
	WebhookPath string

	// UpdatePath is the path for the lead update webhook (default: "/webhook/lead-update")
	UpdatePath string

	// HTTPTimeout is the timeout for HTTP requests (default: 10s)
	HTTPTimeout time.Duration

	// DefaultSource is the default lead source if not specified (default: "API")
	DefaultSource string

	// DefaultPriority is the default priority if not specified (default: PriorityMedium)
	DefaultPriority LeadPriority

	// DefaultAssignedTo is the default assignee if not specified
	DefaultAssignedTo string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig(n8nBaseURL string) Config {
	return Config{
		N8NBaseURL:      strings.TrimRight(n8nBaseURL, "/"),
		WebhookPath:     "/webhook/lead-webhook",
		UpdatePath:      "/webhook/lead-update",
		HTTPTimeout:     10 * time.Second,
		DefaultSource:   "API",
		DefaultPriority: PriorityMedium,
	}
}

// Client is the main lead tracker client that communicates with n8n.
type Client struct {
	config     Config
	httpClient *http.Client
}

// NewClient creates a new LeadTracker client with the given configuration.
func NewClient(cfg Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.HTTPTimeout,
		},
	}
}

// validateLead checks that the lead has all required fields and valid formats.
func validateLead(lead *Lead) ValidationErrors {
	var errs ValidationErrors

	// Name validation
	if strings.TrimSpace(lead.Name) == "" {
		errs = append(errs, ValidationError{Field: "name", Message: "ad soyad zorunludur"})
	} else if len(lead.Name) > 200 {
		errs = append(errs, ValidationError{Field: "name", Message: "ad soyad 200 karakterden uzun olamaz"})
	}

	// Email validation
	if strings.TrimSpace(lead.Email) == "" {
		errs = append(errs, ValidationError{Field: "email", Message: "email zorunludur"})
	} else if _, err := mail.ParseAddress(lead.Email); err != nil {
		errs = append(errs, ValidationError{Field: "email", Message: "geçersiz email formatı"})
	}

	// Phone validation (optional but must be valid if provided)
	if lead.Phone != "" {
		phoneRegex := regexp.MustCompile(`^[\+\d\s\-\(\)]{7,20}$`)
		if !phoneRegex.MatchString(lead.Phone) {
			errs = append(errs, ValidationError{Field: "phone", Message: "geçersiz telefon formatı"})
		}
	}

	// Status validation
	if lead.Status != "" {
		validStatuses := map[LeadStatus]bool{
			StatusNew: true, StatusContacted: true, StatusQualified: true,
			StatusProposed: true, StatusNegotiate: true, StatusWon: true,
			StatusLost: true, StatusOnHold: true,
		}
		if !validStatuses[lead.Status] {
			errs = append(errs, ValidationError{Field: "status", Message: "geçersiz durum değeri"})
		}
	}

	// Priority validation
	if lead.Priority != "" {
		validPriorities := map[LeadPriority]bool{
			PriorityHigh: true, PriorityMedium: true, PriorityLow: true,
		}
		if !validPriorities[lead.Priority] {
			errs = append(errs, ValidationError{Field: "priority", Message: "geçersiz öncelik değeri (Yüksek/Orta/Düşük)"})
		}
	}

	// DealValue validation
	if lead.DealValue < 0 {
		errs = append(errs, ValidationError{Field: "dealValue", Message: "anlaşma değeri negatif olamaz"})
	}

	// FollowUpDate validation
	if lead.FollowUpDate != "" {
		_, err1 := time.Parse("2006-01-02", lead.FollowUpDate)
		_, err2 := time.Parse(time.RFC3339, lead.FollowUpDate)
		if err1 != nil && err2 != nil {
			errs = append(errs, ValidationError{Field: "followUpDate", Message: "tarih formatı YYYY-MM-DD veya RFC3339 olmalıdır"})
		}
	}

	return errs
}

// applyDefaults fills in default values for optional fields.
func (c *Client) applyDefaults(lead *Lead) {
	lead.Name = strings.TrimSpace(lead.Name)
	lead.Email = strings.ToLower(strings.TrimSpace(lead.Email))
	lead.Phone = strings.TrimSpace(lead.Phone)
	lead.Company = strings.TrimSpace(lead.Company)

	if lead.Source == "" {
		lead.Source = c.config.DefaultSource
	}
	if lead.Status == "" {
		lead.Status = StatusNew
	}
	if lead.Priority == "" {
		lead.Priority = c.config.DefaultPriority
	}
	if lead.AssignedTo == "" && c.config.DefaultAssignedTo != "" {
		lead.AssignedTo = c.config.DefaultAssignedTo
	}
}

// SubmitLead validates and sends a new lead to the n8n webhook.
// Returns the webhook response or an error.
func (c *Client) SubmitLead(lead *Lead) (*WebhookResponse, error) {
	// Apply defaults before validation
	c.applyDefaults(lead)

	// Validate
	if errs := validateLead(lead); len(errs) > 0 {
		return nil, errs
	}

	// Serialize
	payload, err := json.Marshal(lead)
	if err != nil {
		return nil, fmt.Errorf("lead serileştirme hatası: %w", err)
	}

	// Send to n8n
	url := c.config.N8NBaseURL + c.config.WebhookPath
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("n8n webhook isteği başarısız: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("yanıt okunamadı: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("n8n hata döndürdü (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var webhookResp WebhookResponse
	if err := json.Unmarshal(body, &webhookResp); err != nil {
		return nil, fmt.Errorf("yanıt ayrıştırma hatası: %w", err)
	}

	return &webhookResp, nil
}

// UpdateLead sends a lead status/metadata update to the n8n update webhook.
func (c *Client) UpdateLead(update *LeadUpdateRequest) (*WebhookResponse, error) {
	if strings.TrimSpace(update.ID) == "" {
		return nil, ValidationErrors{{Field: "id", Message: "lead ID zorunludur"}}
	}

	payload, err := json.Marshal(update)
	if err != nil {
		return nil, fmt.Errorf("güncelleme serileştirme hatası: %w", err)
	}

	url := c.config.N8NBaseURL + c.config.UpdatePath
	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("istek oluşturulamadı: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("n8n güncelleme isteği başarısız: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("yanıt okunamadı: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("n8n hata döndürdü (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var webhookResp WebhookResponse
	if err := json.Unmarshal(body, &webhookResp); err != nil {
		return nil, fmt.Errorf("yanıt ayrıştırma hatası: %w", err)
	}

	return &webhookResp, nil
}

// HTTPHandler returns an http.Handler that accepts lead submissions via HTTP POST.
// This is useful for embedding the lead intake endpoint in your own Go web server.
//
// POST /leads        → SubmitLead
// PATCH /leads/{id}  → UpdateLead
func (c *Client) HTTPHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/leads", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			c.handleSubmitLead(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "Sadece POST desteklenmektedir",
			})
		}
	})

	mux.HandleFunc("/leads/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "Sadece PATCH desteklenmektedir",
			})
			return
		}
		// Extract ID from path: /leads/{id}
		id := strings.TrimPrefix(r.URL.Path, "/leads/")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "Lead ID gereklidir",
			})
			return
		}
		c.handleUpdateLead(w, r, id)
	})

	return mux
}

func (c *Client) handleSubmitLead(w http.ResponseWriter, r *http.Request) {
	var lead Lead
	if err := json.NewDecoder(r.Body).Decode(&lead); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Geçersiz JSON: " + err.Error(),
		})
		return
	}

	resp, err := c.SubmitLead(&lead)
	if err != nil {
		var errs ValidationErrors
		if ve, ok := err.(ValidationErrors); ok {
			errs = ve
			writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
				"error":  "Doğrulama hatası",
				"errors": errs,
			})
			return
		}
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (c *Client) handleUpdateLead(w http.ResponseWriter, r *http.Request, id string) {
	var update LeadUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Geçersiz JSON: " + err.Error(),
		})
		return
	}
	update.ID = id

	resp, err := c.UpdateLead(&update)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
