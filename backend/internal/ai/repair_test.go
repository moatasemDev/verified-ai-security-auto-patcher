package ai

import (
	"context"
	"strings"
	"testing"

	"task/internal/detector"
	"task/internal/patcher"
)

// badSQLHunk يعيد السطر المعيب كما هو، فيرفضه المدقق.
func badSQLHunk() patcher.Hunk {
	return patcher.Hunk{
		ID:          "SQLInjection-1",
		StartLine:   4,
		EndLine:     4,
		Replacement: "\tdb.QueryRow(\"SELECT name FROM users WHERE id = '\" + id + \"'\")",
	}
}

// failingThenGoodProvider مزود مزيف: يفشل في المحاولة الأولى، وينجح في الثانية.
type failingThenGoodProvider struct {
	calls int
}

func (f *failingThenGoodProvider) GeneratePatch(ctx context.Context, req Request) ([]patcher.Hunk, error) {
	f.calls++
	if f.calls == 1 {
		return []patcher.Hunk{badSQLHunk()}, nil
	}
	return StubProvider{}.GeneratePatch(ctx, req)
}

// alwaysBadProvider مزود مزيف: يفشل دائمًا.
type alwaysBadProvider struct {
	calls int
}

func (f *alwaysBadProvider) GeneratePatch(ctx context.Context, req Request) ([]patcher.Hunk, error) {
	f.calls++
	return []patcher.Hunk{badSQLHunk()}, nil
}

func TestRepairRetriesAfterRejection(t *testing.T) {
	code := `package main

func GetUser(id string) {
	db.QueryRow("SELECT name FROM users WHERE id = '" + id + "'")
}`

	findings, err := detector.Detect(code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	p := &failingThenGoodProvider{}
	patched, hunks, err := Repair(context.Background(), p, code, findings)
	if err != nil {
		t.Fatalf("repair failed: %v", err)
	}
	if p.calls != 2 {
		t.Fatalf("expected 2 calls, got %d", p.calls)
	}
	if len(hunks) != 1 {
		t.Fatalf("expected 1 hunk, got %d", len(hunks))
	}
	if !strings.Contains(patched, "?") {
		t.Fatalf("expected patched code to use ?, got:\n%s", patched)
	}
}

func TestRepairFailsAfterTwoAttempts(t *testing.T) {
	code := `package main

func GetUser(id string) {
	db.QueryRow("SELECT name FROM users WHERE id = '" + id + "'")
}`

	findings, err := detector.Detect(code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	p := &alwaysBadProvider{}
	_, _, err = Repair(context.Background(), p, code, findings)
	if err == nil {
		t.Fatalf("expected repair to fail, got no error")
	}
	if p.calls != 2 {
		t.Fatalf("expected 2 calls, got %d", p.calls)
	}
}
