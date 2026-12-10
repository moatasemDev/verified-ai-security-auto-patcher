package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task/internal/ai"
	"task/internal/patcher"
)

const vulnerableCode = "package main\n\nfunc GetUser(id string) {\n\tdb.QueryRow(\"SELECT name FROM users WHERE id = '\" + id + \"'\")\n}"

const fixedLine = "\tdb.QueryRow(\"SELECT name FROM users WHERE id = ?\", id)"

func TestPatchHandlerWithStub(t *testing.T) {
	h := patchHandler(ai.StubProvider{})
	body, _ := json.Marshal(patchRequest{Code: vulnerableCode})
	req := httptest.NewRequest(http.MethodPost, "/api/patch", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp patchResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if resp.Error != "" {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	if len(resp.Hunks) != 1 {
		t.Fatalf("expected 1 hunk, got %d", len(resp.Hunks))
	}
}

func TestVerifyHandlerAcceptsGoodCombination(t *testing.T) {
	hunks := []patcher.Hunk{{
		ID: "SQLInjection-1", StartLine: 4, EndLine: 4, Replacement: fixedLine,
	}}
	body, _ := json.Marshal(verifyRequest{Code: vulnerableCode, Hunks: hunks})
	req := httptest.NewRequest(http.MethodPost, "/api/verify", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	verifyHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp verifyResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !resp.Valid {
		t.Fatalf("expected valid, got error: %s", resp.Error)
	}
}

func TestVerifyHandlerRejectsUnfixed(t *testing.T) {
	body, _ := json.Marshal(verifyRequest{Code: vulnerableCode, Hunks: []patcher.Hunk{}})
	req := httptest.NewRequest(http.MethodPost, "/api/verify", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	verifyHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp verifyResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if resp.Valid {
		t.Fatalf("expected invalid for unfixed code, got valid")
	}
}
