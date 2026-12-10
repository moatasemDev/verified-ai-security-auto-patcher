package verifier

import "testing"

const original = `package main

func GetUser(id string) {
	row := db.QueryRow("SELECT name FROM users WHERE id = '" + id + "'")
	_ = row
	return
}`

func TestVerifyGoodPatch(t *testing.T) {
	patched := `package main

func GetUser(id string) {
	row := db.QueryRow("SELECT name FROM users WHERE id = ?", id)
	_ = row
	return
}`
	if err := Verify(original, patched, "SQLInjection"); err != nil {
		t.Fatalf("good patch should pass, got error: %v", err)
	}
}

func TestVerifyRejectsStub(t *testing.T) {
	patched := `package main

func GetUser(id string) {}`
	if err := Verify(original, patched, "SQLInjection"); err == nil {
		t.Fatalf("stubbed function should be rejected, but Verify passed")
	}
}

func TestVerifyRejectsStillVulnerable(t *testing.T) {
	if err := Verify(original, original, "SQLInjection"); err == nil {
		t.Fatalf("unchanged vulnerable code should be rejected, but Verify passed")
	}
}