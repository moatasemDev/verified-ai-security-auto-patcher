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

## Architecture

### Backend (`backend/`, Go standard library only, `go 1.27`)

- `internal/detector` — AST rules (`go/ast`) that find known dangerous
  patterns: SQL injection, command injection, path traversal, weak
  crypto, insecure TLS.
- `internal/verifier` — parses original and patched code, extracts
  signatures, compares them, re-runs the detector, and rejects new
  suspicious imports (`os/exec`, `unsafe`) that were not in the original.
- `internal/patcher` — applies hunks by line numbers from the ORIGINAL
  file, sorted last-to-first so earlier hunks never shift later ones;
  overlapping hunks are rejected.
- `internal/ai` — a `Provider` interface with two implementations: a
  `StubProvider` (known SQLi fix, used in tests and when no key is set)
  and a `GroqProvider` (OpenAI-compatible API, model
  `openai/gpt-oss-120b`, temperature 0). `Repair` retries once with the
  verifier's rejection as feedback.
- `internal/quota` — a mutex-guarded windowed counter: 30 AI requests
  per minute, shared by all requests.
- `cmd/server` — HTTP API on `:8080`:
  - `POST /api/patch` `{code}` → detect → repair → `{hunks, patched}`
    (or `{error}`); 10s timeout, 1 MB body limit, 429 when quota is out.
  - `POST /api/verify` `{code, hunks}` → apply + verify →
    `{valid, patched}`; local only, no AI call, no quota.
  - CORS allows the dev frontend at `http://localhost:5173`.

### Frontend (`frontend/`, React + TypeScript + Vite)

- Paste code, click **Fix with AI**, toggle each hunk, see the live
  side-by-side diff and live verification, export `patched.go`.
- `src/api.ts` calls the backend; `src/DiffView.tsx` renders the
  original/patched lines with changed lines highlighted;
  `src/App.tsx` holds the state and the toggle logic.

## Run it

```bash
# Terminal 1 — backend (from the repo root)
cd backend
go run ./cmd/server   # listens on :8080


```

Without `GROQ_API_KEY` the server uses the stub provider (still a real
end-to-end run for the SQLi example). With a key it uses Groq:

```bash
export GROQ_API_KEY=...   # never commit the key
go run ./cmd/server
```

```bash
# Terminal 2 — frontend (from the repo root)
cd frontend
npm install
npm run dev   # http://localhost:5173
```

## Tests

```bash
cd backend && go test ./... -count=1   # 16 tests
cd frontend && npm test                # 2 tests (vitest + jsdom)
```

## Budgets

- 10s total per patch request; the Groq HTTP client times out at 9s.
- 30 AI requests per minute, shared across concurrent requests
  (mutex-guarded quota).
- 1 MB maximum request body.
- Repair loop: at most 2 attempts, then a declared error.

## Known limits / open points

- Detector checks `Query`, `QueryRow`, `Exec` only — no `*Context`
  variants yet; at most one finding per call.
- `go test -race ./...` cannot run on Windows here (needs cgo/gcc,
  which are not installed); plain `go test ./...` passes.
- The verifier's anti-stub rule needs an original function of 3+ lines;
  it does not reject newly added functions and does not record method
  receivers.
- A hunk with an empty replacement leaves a blank line instead of
  deleting the line.
- The diff view compares lines by position; it is not a full diff
  algorithm.
- Adversarial-comment and concurrency tests are Day 3 work.