package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"task/internal/patcher"
)

// GroqProvider يتصل بـ Groq عبر واجهة متوافقة مع OpenAI.
type GroqProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGroqProvider(apiKey, model string) *GroqProvider {
	return &GroqProvider{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: 9 * time.Second},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatChoice struct {
	Message chatMessage `json:"message"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
}

type hunkJSON struct {
	ID          string `json:"id"`
	StartLine   int    `json:"startLine"`
	EndLine     int    `json:"endLine"`
	Replacement string `json:"replacement"`
}

// buildPrompt يبني نص الرسالة: قائمة الثغرات أولًا، ثم التغذية الراجعة إن وجدت، ثم الكود كاملًا.
func buildPrompt(req Request) string {
	var b strings.Builder
	b.WriteString("Fix these vulnerabilities in the Go code below. Return one hunk per vulnerability.\n\nFindings:\n")
	for _, f := range req.Findings {
		fmt.Fprintf(&b, "- %s at line %d: %s\n", f.ID, f.Line, f.Message)
	}
	if req.Feedback != "" {
		b.WriteString("\nPrevious attempt failed verification:\n")
		b.WriteString(req.Feedback)
		b.WriteString("\nFix the problem above and return corrected hunks.\n")
	}
	b.WriteString("\nCode:\n```go\n")
	b.WriteString(req.Code)
	b.WriteString("\n```\n")
	return b.String()
}

// extractJSON يزيل أسوار ```json إن وجدت حول الرد، ويعيد النص النظيف.
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func (g *GroqProvider) GeneratePatch(ctx context.Context, req Request) ([]patcher.Hunk, error) {
	body, err := json.Marshal(chatRequest{
		Model: g.model,
		Messages: []chatMessage{
			{Role: "system", Content: "You fix Go security vulnerabilities. Return ONLY a JSON array of hunks, no other text. Each hunk: {\"id\": \"...\", \"startLine\": 1, \"endLine\": 1, \"replacement\": \"...\"}. Lines are 1-based, counted in the original file. Do not delete functions. Do not change function signatures."},
			{Role: "user", Content: buildPrompt(req)},
		},
		Temperature: 0,
	})
	if err != nil {
		return nil, fmt.Errorf("ai: marshal request: %w", err)
	}

	req2, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ai: build request: %w", err)
	}
	req2.Header.Set("Authorization", "Bearer "+g.apiKey)
	req2.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req2)
	if err != nil {
		return nil, fmt.Errorf("ai: call groq: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ai: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ai: groq status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var decoded chatResponse
	if err := json.Unmarshal(respBody, &decoded); err != nil {
		return nil, fmt.Errorf("ai: decode response: %w", err)
	}
	if len(decoded.Choices) == 0 {
		return nil, fmt.Errorf("ai: groq returned no choices")
	}

	content := extractJSON(decoded.Choices[0].Message.Content)
	var hunksJSON []hunkJSON
	if err := json.Unmarshal([]byte(content), &hunksJSON); err != nil {
		return nil, fmt.Errorf("ai: decode hunks: %w", err)
	}

	hunks := make([]patcher.Hunk, 0, len(hunksJSON))
	for _, h := range hunksJSON {
		hunks = append(hunks, patcher.Hunk{
			ID:          h.ID,
			StartLine:   h.StartLine,
			EndLine:     h.EndLine,
			Replacement: h.Replacement,
		})
	}
	return hunks, nil
}
