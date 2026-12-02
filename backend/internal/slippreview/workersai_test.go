package slippreview

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorkersAIReaderParsesSlipJSONAndHidesRawResponse(t *testing.T) {
	var seenAuth, seenPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		seenPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": map[string]any{
				"response": "```json\n{\"type\":\"transfer\",\"issuer\":\"scb\",\"amount_baht\":\"320.50\",\"occurred_at\":\"2026-11-20T12:15:00+07:00\",\"sender_name\":\"นางสาว มีนา รักออม\",\"sender_bank\":\"scb\",\"sender_suffix\":\"1234\",\"recipient_name\":\"นาย สมชาย ใจดี\",\"recipient_bank\":\"kbank\",\"recipient_suffix\":\"5678\",\"reference\":\"SCB20261120001\"}\n```",
			},
		})
	}))
	defer srv.Close()

	reader := NewWorkersAIReaderWithBaseURL(srv.URL, "acc-123", "tok-secret", "")
	res, err := reader.ReadDirect(context.Background(), []byte{0xFF, 0xD8, 0xFF, 0xE0})
	if err != nil {
		t.Fatalf("ReadDirect failed: %v", err)
	}
	if seenAuth != "Bearer tok-secret" {
		t.Errorf("auth header = %q; want Bearer tok-secret", seenAuth)
	}
	if !strings.HasSuffix(seenPath, "/accounts/acc-123/ai/run/"+DefaultWorkersAIModel) {
		t.Errorf("unexpected endpoint path: %s", seenPath)
	}
	if res.Document.Issuer != "scb" || res.Document.AmountSatang != "32050" || res.Document.Reference != "SCB20261120001" {
		t.Fatalf("unexpected document: %+v", res.Document)
	}
	if res.ReferenceTrusted {
		t.Error("reference_trusted must stay false")
	}
	if res.Parties.Sender == nil || res.Parties.Sender.Name != "นางสาว มีนา รักออม" || res.Parties.Sender.BankCode != "scb" || res.Parties.Sender.AccountSuffix != "1234" {
		t.Fatalf("unexpected sender: %+v", res.Parties.Sender)
	}
	if res.Parties.Recipient == nil || res.Parties.Recipient.Name != "นาย สมชาย ใจดี" || res.Parties.Recipient.BankCode != "kbank" || res.Parties.Recipient.AccountSuffix != "5678" {
		t.Fatalf("unexpected recipient: %+v", res.Parties.Recipient)
	}
	if len(res.ReviewReasons) != 0 {
		t.Errorf("expected zero review reasons for complete high-confidence slip, got %v", res.ReviewReasons)
	}
}

func TestWorkersAIReaderFlagsIncompleteSlipForReview(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": map[string]any{
				"response": `{"type":"payment","issuer":"7eleven","amount_baht":"89.00","occurred_at":"","sender_name":"","recipient_name":"7-Eleven","reference":""}`,
			},
		})
	}))
	defer srv.Close()

	reader := NewWorkersAIReaderWithBaseURL(srv.URL, "acc-123", "tok-secret", "@cf/meta/llama-4-scout-17b-16e-instruct")
	res, err := reader.ReadDirect(context.Background(), []byte{0xFF, 0xD8, 0xFF, 0xE0})
	if err != nil {
		t.Fatalf("ReadDirect failed: %v", err)
	}
	if res.Document.Issuer != "7eleven" || res.Document.AmountSatang != "8900" {
		t.Fatalf("unexpected 7-eleven receipt doc: %+v", res.Document)
	}
	if len(res.ReviewReasons) == 0 || res.ReviewReasons[0] != "date_needs_review" {
		t.Fatalf("expected date_needs_review, got %v", res.ReviewReasons)
	}
}
