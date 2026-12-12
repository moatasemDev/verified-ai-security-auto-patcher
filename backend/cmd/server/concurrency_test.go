package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"task/internal/ai"
	"task/internal/patcher"
)

func TestVerifyHandlerConcurrent(t *testing.T) {
	hunks := []patcher.Hunk{{
		ID: "SQLInjection-1", StartLine: 4, EndLine: 4, Replacement: fixedLine,
	}}
	body, _ := json.Marshal(verifyRequest{Code: vulnerableCode, Hunks: hunks})

	var wg sync.WaitGroup
	errs := make(chan string, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/verify", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			verifyHandler(rec, req)
			if rec.Code != http.StatusOK {
				errs <- "expected 200"
				return
			}
			var resp verifyResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				errs <- "decode failed"
				return
			}
			if !resp.Valid {
				errs <- "expected valid"
			}
		}()
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}

func TestPatchHandlerConcurrentWithStub(t *testing.T) {
	h := patchHandler(ai.StubProvider{})
	body, _ := json.Marshal(patchRequest{Code: vulnerableCode})

	var wg sync.WaitGroup
	errs := make(chan string, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/patch", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			h(rec, req)
			if rec.Code != http.StatusOK {
				errs <- "expected 200"
				return
			}
			var resp patchResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				errs <- "decode failed"
				return
			}
			if resp.Error != "" {
				errs <- resp.Error
				return
			}
			if len(resp.Hunks) != 1 {
				errs <- "expected 1 hunk"
			}
		}()
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}