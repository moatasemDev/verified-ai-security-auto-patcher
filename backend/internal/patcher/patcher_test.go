package patcher

import "testing"

func TestApplyHunksTwoHunks(t *testing.T) {
	original := "line1\nline2\nline3\nline4\nline5"
	hunks := []Hunk{
		{ID: "top", StartLine: 2, EndLine: 2, Replacement: "new2a\nnew2b\nnew2c"},
		{ID: "bottom", StartLine: 4, EndLine: 4, Replacement: "new4"},
	}
	got, err := ApplyHunks(original, hunks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "line1\nnew2a\nnew2b\nnew2c\nline3\nnew4\nline5"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestApplyHunksOverlapRejected(t *testing.T) {
	original := "line1\nline2\nline3"
	hunks := []Hunk{
		{ID: "a", StartLine: 2, EndLine: 3, Replacement: "x"},
		{ID: "b", StartLine: 3, EndLine: 3, Replacement: "y"},
	}
	if _, err := ApplyHunks(original, hunks); err == nil {
		t.Fatalf("overlapping hunks should be rejected, but no error was returned")
	}
}