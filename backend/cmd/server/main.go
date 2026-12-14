package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"task/internal/ai"
	"task/internal/detector"
	"task/internal/patcher"
	"task/internal/quota"
	"task/internal/verifier"
)

type patchRequest struct {
	Code string `json:"code"`
}

type patchResponse struct {
	Hunks   []patcher.Hunk `json:"hunks"`
	Patched string         `json:"patched"`
	Error   string         `json:"error,omitempty"`
}

type verifyRequest struct {
	Code  string         `json:"code"`
	Hunks []patcher.Hunk `json:"hunks"`
}

type verifyResponse struct {
	Valid             bool               `json:"valid"`
	Parses            bool               `json:"parses"`
	RemainingFindings []detector.Finding `json:"remainingFindings"`
	Patched           string             `json:"patched"`
	Error             string             `json:"error,omitempty"`
}

// q هي الحصّة المشتركة لكل الطلبات: 30 طلب ذكاء في الدقيقة.
var q = quota.New(30, time.Minute)

func main() {
	provider := chooseProvider()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/patch", patchHandler(provider))
	mux.HandleFunc("/api/verify", verifyHandler)
	fmt.Println("DeepSafer server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", cors(mux)))
}

// chooseProvider يختار Groq إذا كان المفتاح موجودًا، والمزود الوهمي إن لم يكن.
func chooseProvider() ai.Provider {
	key := os.Getenv("GROQ_API_KEY")
	if key == "" {
		fmt.Println("GROQ_API_KEY not set, using stub provider")
		return ai.StubProvider{}
	}
	return ai.NewGroqProvider(key, "openai/gpt-oss-20b")
}

func patchHandler(p ai.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req patchRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, patchResponse{Error: "invalid JSON: " + err.Error()})
			return
		}
		if countLines(req.Code) > 1000 {
			writeJSON(w, http.StatusBadRequest, patchResponse{Error: "code exceeds 1000 lines"})
			return
		}
		if !q.Allow() {
			writeJSON(w, http.StatusTooManyRequests, patchResponse{Error: "quota exceeded, try again later"})
			return
		}
		//زودنا بسسب ضعف الشبكه وتاخر الرد الاضل Second10
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		findings, err := detector.Detect(req.Code)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, patchResponse{Error: err.Error()})
			return
		}
		if len(findings) == 0 {
			writeJSON(w, http.StatusOK, patchResponse{Hunks: []patcher.Hunk{}, Patched: req.Code})
			return
		}
		patched, hunks, err := ai.Repair(ctx, p, req.Code, findings)
		if err != nil {
			writeJSON(w, http.StatusOK, patchResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, patchResponse{Hunks: hunks, Patched: patched})
	}
}

// countLines counts source lines; a trailing newline does not add a line.
func countLines(code string) int {
	if code == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(code, "\n"), "\n") + 1
}

func verifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req verifyRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, verifyResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	patched, err := patcher.ApplyHunks(req.Code, req.Hunks)
	if err != nil {
		writeJSON(w, http.StatusOK, verifyResponse{Valid: false, RemainingFindings: []detector.Finding{}, Error: err.Error()})
		return
	}
	// parses و remainingFindings منفصلتان: الكود قد يُقرأ كـ Go صحيح
	// ومع ذلك تبقى فيه ثغرة إذا أطفأ المستخدم إصلاحها.
	_, _, parseErr := verifier.Parse(patched)
	remaining := []detector.Finding{}
	if parseErr == nil {
		if found, derr := detector.Detect(patched); derr == nil && found != nil {
			remaining = found
		}
	}
	if err := verifier.Verify(req.Code, patched, ""); err != nil {
		writeJSON(w, http.StatusOK, verifyResponse{Valid: false, Parses: parseErr == nil, RemainingFindings: remaining, Patched: patched, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, verifyResponse{Valid: true, Parses: true, RemainingFindings: remaining, Patched: patched})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// cors يسمح لواجهة التطوير على localhost:5173 باستدعاء الـ API.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
