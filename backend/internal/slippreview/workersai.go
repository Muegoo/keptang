package slippreview

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	slipreader "github.com/Muegoo/slip-reader"
	"github.com/Muegoo/keptang/backend/internal/money"
)

const DefaultWorkersAIModel = "@cf/google/gemma-3-12b-it"

const workersAISlipPrompt = `You are a Thai bank slip and receipt extractor. Extract fields from the image and reply with ONLY a valid JSON object (no markdown, no explanation) with this exact schema:
{
  "type": "transfer" | "payment" | "topup" | "unknown",
  "issuer": "bbl" | "kbank" | "scb" | "ktb" | "ttb" | "bay" | "gsb" | "uob" | "kkp" | "dime" | "7eleven" | "unknown",
  "amount_baht": "string like 250.50 or empty",
  "occurred_at": "RFC3339 timestamp with +07:00 timezone (convert Buddhist Era year minus 543) or empty",
  "sender_name": "full sender name or empty",
  "sender_bank": "bank code (bbl/kbank/scb/ktb/ttb/bay/gsb/uob/kkp) or empty",
  "sender_suffix": "last 4 visible digits of sender account or empty",
  "recipient_name": "full recipient or merchant name or empty",
  "recipient_bank": "bank code or empty",
  "recipient_suffix": "last 4 visible digits of recipient account or empty",
  "reference": "transaction reference or receipt number or empty"
}
Rules: Never invent missing values. Use empty string if unreadable or masked.`

// DirectReader allows an OCR/AI backend to return a structured slip response directly.
type DirectReader interface {
	ReadDirect(ctx context.Context, imageBytes []byte) (*response, error)
}

// WorkersAIReader calls Cloudflare Workers AI REST API with a Vision LLM to parse Thai slips.
type WorkersAIReader struct {
	accountID string
	apiToken  string
	model     string
	baseURL   string
	client    *http.Client
}

func NewWorkersAIReader(accountID, apiToken, model string) *WorkersAIReader {
	if strings.TrimSpace(model) == "" {
		model = DefaultWorkersAIModel
	}
	return &WorkersAIReader{
		accountID: strings.TrimSpace(accountID),
		apiToken:  strings.TrimSpace(apiToken),
		model:     strings.TrimSpace(model),
		baseURL:   "https://api.cloudflare.com/client/v4",
		client: &http.Client{
			Timeout:       ocrTimeout,
			Transport:     boundedTransport{base: &http.Transport{}},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// NewWorkersAIReaderWithBaseURL is used in tests to point to a local httptest server.
func NewWorkersAIReaderWithBaseURL(baseURL, accountID, apiToken, model string) *WorkersAIReader {
	r := NewWorkersAIReader(accountID, apiToken, model)
	r.baseURL = strings.TrimRight(baseURL, "/")
	return r
}

func (r *WorkersAIReader) Read(ctx context.Context, imageBytes []byte) (*slipreader.Document, error) {
	parsed, err := r.extract(ctx, imageBytes)
	if err != nil {
		return nil, err
	}
	doc := &slipreader.Document{
		Type:         parseDocType(parsed.Type),
		Issuer:       slipreader.Issuer(strings.ToLower(strings.TrimSpace(parsed.Issuer))),
		Counterparty: strings.TrimSpace(parsed.RecipientName),
		Ref:          strings.TrimSpace(parsed.Reference),
	}
	if amt, err := money.ParseBaht(strings.TrimSpace(parsed.AmountBaht)); err == nil && amt > 0 {
		doc.AmountSatang = int64(amt)
		doc.Confidence.Amount = slipreader.LevelHigh
	} else {
		doc.Confidence.Amount = slipreader.LevelMissing
	}
	if ts, err := time.Parse(time.RFC3339, strings.TrimSpace(parsed.OccurredAt)); err == nil {
		doc.OccurredAt = ts
		doc.Confidence.OccurredAt = slipreader.LevelHigh
	} else {
		doc.Confidence.OccurredAt = slipreader.LevelMissing
	}
	if doc.Counterparty != "" {
		doc.Confidence.Counterparty = slipreader.LevelHigh
	} else {
		doc.Confidence.Counterparty = slipreader.LevelMissing
	}
	return doc, nil
}

func (r *WorkersAIReader) ReadDirect(ctx context.Context, imageBytes []byte) (*response, error) {
	parsed, err := r.extract(ctx, imageBytes)
	if err != nil {
		return nil, err
	}
	res := buildAIResponse(parsed)
	return &res, nil
}

type aiSlipPayload struct {
	Type            string `json:"type"`
	Issuer          string `json:"issuer"`
	AmountBaht      string `json:"amount_baht"`
	OccurredAt      string `json:"occurred_at"`
	SenderName      string `json:"sender_name"`
	SenderBank      string `json:"sender_bank"`
	SenderSuffix    string `json:"sender_suffix"`
	RecipientName   string `json:"recipient_name"`
	RecipientBank   string `json:"recipient_bank"`
	RecipientSuffix string `json:"recipient_suffix"`
	Reference       string `json:"reference"`
}

func (r *WorkersAIReader) extract(ctx context.Context, imageBytes []byte) (aiSlipPayload, error) {
	if r.accountID == "" || r.apiToken == "" {
		return aiSlipPayload{}, errors.New("workers ai credentials missing")
	}
	mimeType := sniffImageType(imageBytes)
	if mimeType != "image/jpeg" && mimeType != "image/png" && mimeType != "image/webp" {
		mimeType = "image/jpeg"
	}
	dataURI := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(imageBytes)

	reqBody := map[string]any{
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": workersAISlipPrompt},
					{"type": "image_url", "image_url": map[string]string{"url": dataURI}},
				},
			},
		},
		"max_tokens":  512,
		"temperature": 0,
	}
	encoded, err := json.Marshal(reqBody)
	if err != nil {
		return aiSlipPayload{}, err
	}

	endpoint := fmt.Sprintf("%s/accounts/%s/ai/run/%s", r.baseURL, r.accountID, r.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return aiSlipPayload{}, err
	}
	req.Header.Set("Authorization", "Bearer "+r.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return aiSlipPayload{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return aiSlipPayload{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return aiSlipPayload{}, fmt.Errorf("workers ai returned status %d", resp.StatusCode)
	}

	text, err := extractWorkersAIText(body)
	if err != nil {
		return aiSlipPayload{}, err
	}
	return parseAISlipJSON(text)
}

func extractWorkersAIText(body []byte) (string, error) {
	var envelope struct {
		Success bool `json:"success"`
		Result  struct {
			Response string `json:"response"`
			Choices  []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return "", fmt.Errorf("decode workers ai envelope: %w", err)
	}
	if !envelope.Success {
		return "", errors.New("workers ai reported failure")
	}
	if s := strings.TrimSpace(envelope.Result.Response); s != "" {
		return s, nil
	}
	if len(envelope.Result.Choices) > 0 {
		if s := strings.TrimSpace(envelope.Result.Choices[0].Message.Content); s != "" {
			return s, nil
		}
	}
	return "", errors.New("workers ai returned empty content")
}

func parseAISlipJSON(raw string) (aiSlipPayload, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)
	start := strings.IndexByte(cleaned, '{')
	end := strings.LastIndexByte(cleaned, '}')
	if start < 0 || end <= start {
		return aiSlipPayload{}, errors.New("workers ai response has no json object")
	}
	var out aiSlipPayload
	if err := json.Unmarshal([]byte(cleaned[start:end+1]), &out); err != nil {
		return aiSlipPayload{}, fmt.Errorf("decode ai slip json: %w", err)
	}
	return out, nil
}

func parseDocType(raw string) slipreader.DocType {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "transfer":
		return slipreader.DocTypeTransfer
	case "payment":
		return slipreader.DocType("payment")
	case "topup":
		return slipreader.DocType("topup")
	default:
		return slipreader.DocTypeUnknown
	}
}

func normalizeBankCode(raw string) string {
	code := strings.ToLower(strings.TrimSpace(raw))
	switch code {
	case "bbl", "kbank", "scb", "ktb", "ttb", "bay", "gsb", "uob", "kkp":
		return code
	default:
		return bankCodeForLine(raw)
	}
}

func normalizeSuffix(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) != 4 {
		return ""
	}
	for i := 0; i < 4; i++ {
		if s[i] < '0' || s[i] > '9' {
			return ""
		}
	}
	return s
}

func buildAIParty(name, bank, suffix string) *Party {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	p := partyFromName(name)
	p.BankCode = normalizeBankCode(bank)
	p.AccountSuffix = normalizeSuffix(suffix)
	return p
}

func buildAIResponse(p aiSlipPayload) response {
	docType := parseDocType(p.Type)
	issuer := strings.ToLower(strings.TrimSpace(p.Issuer))
	if issuer == "" {
		issuer = "unknown"
	}

	var amountSatang int64
	amountConf := slipreader.LevelMissing
	if amt, err := money.ParseBaht(strings.TrimSpace(p.AmountBaht)); err == nil && amt > 0 {
		amountSatang = int64(amt)
		amountConf = slipreader.LevelHigh
	}

	var when *string
	dateConf := slipreader.LevelMissing
	if ts, err := time.Parse(time.RFC3339, strings.TrimSpace(p.OccurredAt)); err == nil {
		formatted := ts.Format(time.RFC3339)
		when = &formatted
		dateConf = slipreader.LevelHigh
	}

	counterparty := strings.TrimSpace(p.RecipientName)
	counterpartyConf := slipreader.LevelMissing
	if counterparty != "" {
		counterpartyConf = slipreader.LevelHigh
	}

	sender := buildAIParty(p.SenderName, p.SenderBank, p.SenderSuffix)
	recipient := buildAIParty(p.RecipientName, p.RecipientBank, p.RecipientSuffix)

	reasons := make([]string, 0, 4)
	if amountConf != slipreader.LevelHigh || amountSatang <= 0 {
		reasons = append(reasons, "amount_needs_review")
	}
	if counterpartyConf != slipreader.LevelHigh || (docType == slipreader.DocTypeTransfer && (recipient == nil || !recipient.Complete || recipient.Confidence != "high")) {
		reasons = append(reasons, "counterparty_needs_review")
	}
	if docType == slipreader.DocTypeTransfer && (sender == nil || !sender.Complete || sender.Confidence != "high") {
		reasons = append(reasons, "sender_needs_review")
	}
	if dateConf != slipreader.LevelHigh || when == nil {
		reasons = append(reasons, "date_needs_review")
	}

	return response{
		Document: documentResponse{
			Type:         string(docType),
			Issuer:       issuer,
			AmountSatang: fmt.Sprintf("%d", amountSatang),
			OccurredAt:   when,
			Counterparty: counterparty,
			Reference:    strings.TrimSpace(p.Reference),
			Confidence: slipreader.Confidence{
				Amount:       amountConf,
				Counterparty: counterpartyConf,
				OccurredAt:   dateConf,
			},
		},
		Parties:          partiesResponse{Sender: sender, Recipient: recipient},
		ReferenceTrusted: false,
		ReviewReasons:    reasons,
	}
}
