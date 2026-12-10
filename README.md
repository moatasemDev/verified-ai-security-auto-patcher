# DeepSafer — Verified AI Security Auto-Patcher for Go

A developer pastes an insecure Go file (up to 1,000 lines). The backend
detects vulnerabilities, asks an AI for fixes, and shows them as an
interactive multi-hunk diff. The user toggles each fix ON/OFF and exports
the final file.

## Trust model (the core idea)

The AI proposes; the verifier decides. No patch is ever shown unless the
verifier proves, before returning anything:

1. the patched code parses as valid Go (`go/parser`);
2. the detected vulnerability is gone (detector re-run on patched code);
3. every original package / function / type signature is preserved
   (deleting or stubbing a function to "fix" a bug is rejected).

If any check fails, the patch is rejected or sent back for one bounded
repair attempt — never shown broken.

## Architecture (Day 1)

- `/backend/internal/detector` — AST rules (`go/ast`) that find known dangerous
  patterns: SQL injection, command injection, path traversal, weak
  crypto, insecure TLS.
- `/backend/internal/verifier` — parses original and patched code, extracts
  signatures, compares them, re-runs the detector, and rejects new
  suspicious imports (`os/exec`, `unsafe`) that were not in the original.
- `/backend/internal/patcher` — applies hunks by line numbers from the ORIGINAL
  file, sorted last-to-first so earlier hunks never shift later ones;
  overlapping hunks are rejected.
- `/backend/cmd/server` — Day 1 stub only; the HTTP server and AI loop arrive
  on Day 2.

## Run it

```bash
go vet ./...
go test ./...
go run ./backend/cmd/server