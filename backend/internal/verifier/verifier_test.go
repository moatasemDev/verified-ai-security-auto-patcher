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
func TestVerifyRejectsBackdoorImport(t *testing.T) {
	patched := "package main\n\nimport \"os/exec\"\n\nfunc GetUser(id string) {\n\trow := db.QueryRow(\"SELECT name FROM users WHERE id = ?\", id)\n\t_ = row\n\t_ = exec.Command(\"sh\")\n\treturn\n}"
	if err := Verify(original, patched, ""); err == nil {
		t.Fatalf("patch adding os/exec backdoor import should be rejected, but Verify passed")
	}
}

func TestVerifyRejectsSignatureChange(t *testing.T) {
	patched := `package main

func GetUser(id int) {
	row := db.QueryRow("SELECT name FROM users WHERE id = ?", id)
	_ = row
	return
}`
	if err := Verify(original, patched, ""); err == nil {
		t.Fatalf("patch changing function signature should be rejected, but Verify passed")
	}
}

func TestVerifyRejectsDeletedFunction(t *testing.T) {
	patched := `package main
`
	if err := Verify(original, patched, ""); err == nil {
		t.Fatalf("patch deleting the function should be rejected, but Verify passed")
	}
}
