package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newInvoiceTestAPI(t *testing.T) (*sql.DB, *gin.Engine) {
	t.Helper()

	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "invoices.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := runMigrations(db); err != nil {
		db.Close()
		t.Fatal(err)
	}

	if _, err := db.Exec(`
		INSERT INTO forms (id, owner_id, name, domain, amount_sats, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, "form-1", "owner-1", "Test Form", "localhost", 5, time.Now().UTC()); err != nil {
		db.Close()
		t.Fatal(err)
	}

	state := &AppState{DB: db, BlinkApiKey: "test-key", BlinkWalletID: "test-wallet"}
	router := gin.New()
	router.POST("/api/invoices", state.createInvoice)
	router.GET("/api/invoices/:id", state.getInvoice)

	t.Cleanup(func() { db.Close() })
	return db, router
}

func postInvoice(router *gin.Engine, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/invoices", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func withBlink(fn func(context.Context, string, string, int64, string) (*blinkInvoiceResult, error)) func() {
	previous := createBlink
	createBlink = fn
	return func() { createBlink = previous }
}

func TestCreateInvoiceReturnsPaymentHashAndPersistsTransactionally(t *testing.T) {
	db, router := newInvoiceTestAPI(t)
	restore := withBlink(func(_ context.Context, _, _ string, _ int64, _ string) (*blinkInvoiceResult, error) {
		return &blinkInvoiceResult{PaymentRequest: "lnbc1invoice", PaymentHash: "hash-1"}, nil
	})
	defer restore()

	recorder := postInvoice(router, `{
		"form_id":"form-1",
		"sender_name":"Alice",
		"sender_email":"alice@example.com",
		"body":"Hello from Alice, this is long enough."
	}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body.String())
	}

	var response InvoiceResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.PaymentHash != "hash-1" || response.PaymentRequest != "lnbc1invoice" {
		t.Fatalf("unexpected invoice response: %+v", response)
	}
	if response.Status != "pending" {
		t.Fatalf("expected pending status, got %q", response.Status)
	}

	var messages, invoices int
	db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&messages)
	db.QueryRow("SELECT COUNT(*) FROM invoices").Scan(&invoices)
	if messages != 1 || invoices != 1 {
		t.Fatalf("expected 1 message and 1 invoice, got %d and %d", messages, invoices)
	}
}

func TestCreateInvoiceValidatesPayloadBeforeProviderCall(t *testing.T) {
	_, router := newInvoiceTestAPI(t)

	calls := 0
	restore := withBlink(func(_ context.Context, _, _ string, _ int64, _ string) (*blinkInvoiceResult, error) {
		calls++
		return &blinkInvoiceResult{PaymentRequest: "lnbc1", PaymentHash: "hash"}, nil
	})
	defer restore()

	cases := []struct {
		name string
		body string
	}{
		{"missing form_id", `{"sender_name":"Alice","sender_email":"a@b.com","body":"a long enough body"}`},
		{"missing sender_name", `{"form_id":"form-1","sender_email":"a@b.com","body":"a long enough body"}`},
		{"invalid sender_email", `{"form_id":"form-1","sender_name":"Alice","sender_email":"nope","body":"a long enough body"}`},
		{"short body", `{"form_id":"form-1","sender_name":"Alice","sender_email":"a@b.com","body":"short"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := postInvoice(router, tc.body)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}
	if calls != 0 {
		t.Fatalf("provider called %d times for invalid payloads", calls)
	}
}

func TestInvoiceStatusCheck(t *testing.T) {
	db, router := newInvoiceTestAPI(t)

	if _, err := db.Exec(`
		INSERT INTO messages (id, form_id, sender_name, sender_email, body, status, created_at)
		VALUES ('message-1', 'form-1', 'Alice', 'a@b.com', 'a long enough body', 'pending', ?)
	`, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO invoices (
			id, message_id, amount_sats, payment_request, payment_hash, status, created_at, expires_at
		) VALUES ('invoice-1', 'message-1', 5, 'lnbc1', 'hash-1', 'pending', ?, ?)
	`, time.Now().UTC(), time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/invoices/invoice-1", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, response.Body.String())
	}
	var status InvoiceStatusResponse
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Status != "pending" || status.PaidAt != nil {
		t.Fatalf("unexpected pending status: %+v", status)
	}

	if _, err := db.Exec(`
		UPDATE invoices SET status = 'paid', paid_at = ? WHERE id = 'invoice-1'
	`, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/invoices/invoice-1", nil))
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Status != "paid" || status.PaidAt == nil {
		t.Fatalf("unexpected paid status: %+v", status)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/invoices/missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing invoice, got %d", response.Code)
	}
}

func TestBlinkClientHandlesGraphQLErrorsAndEmptyHash(t *testing.T) {
	previousURL := blinkAPIURL
	previousClient := blinkHTTPClient
	defer func() {
		blinkAPIURL = previousURL
		blinkHTTPClient = previousClient
	}()

	var authHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("X-API-KEY")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errors":[{"message":"insufficient balance"}]}`))
	}))
	defer server.Close()
	blinkAPIURL = server.URL
	blinkHTTPClient = server.Client()

	_, err := createBlinkInvoice(context.Background(), "key", "wallet", 5, "memo")
	if err == nil || !strings.Contains(err.Error(), "insufficient balance") {
		t.Fatalf("expected top-level GraphQL error, got %v", err)
	}
	if authHeader != "key" {
		t.Fatalf("expected API key header, got %q", authHeader)
	}

	emptyHashServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"lnInvoiceCreate":{"invoice":{"paymentRequest":"lnbc1","paymentHash":""}}}}`))
	}))
	defer emptyHashServer.Close()
	blinkAPIURL = emptyHashServer.URL

	_, err = createBlinkInvoice(context.Background(), "key", "wallet", 5, "memo")
	if err == nil || !strings.Contains(err.Error(), "empty payment hash") {
		t.Fatalf("expected empty payment hash error, got %v", err)
	}

	if _, err := createBlinkInvoice(context.Background(), "", "wallet", 5, "memo"); err == nil {
		t.Fatal("expected missing API key error")
	}
	if _, err := createBlinkInvoice(context.Background(), "key", "", 5, "memo"); err == nil {
		t.Fatal("expected missing wallet id error")
	}
}
