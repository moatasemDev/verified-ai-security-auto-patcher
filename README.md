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
  suspicious imports (`os/exec`, `unsafe`, `syscall`), any new external
  (non-standard-library) import, and patches that leave an unused import.
- `internal/patcher` — applies hunks by line numbers from the ORIGINAL
  file, sorted last-to-first so earlier hunks never shift later ones;
  overlapping hunks are rejected.
- `internal/ai` — a `Provider` interface with two implementations: a
  `StubProvider` (known SQLi fix, used in tests and when no key is set)
  and a `GroqProvider` (OpenAI-compatible API, model
  `openai/gpt-oss-20b`, temperature 0). `Repair` retries once with the
  verifier's rejection as feedback.
- `internal/quota` — a mutex-guarded windowed counter: 30 AI requests
  per minute, shared by all requests.
- `cmd/server` — HTTP API on `:8080`:
  - `POST /api/patch` `{code}` → detect → repair → `{hunks, patched}`
    (or `{error}`); 10s timeout, 1,000-line and 1 MB limits, 429 when quota is out.
  - `POST /api/verify` `{code, hunks}` → apply + verify →
    `{valid, patched, parses, remainingFindings}`; local only, no AI call, no quota.
  - CORS allows the dev frontend at `http://localhost:5173`.

### Frontend (`frontend/`, React + TypeScript + Vite)

- Paste code, click **Fix with AI**, toggle each hunk, see the live
  side-by-side diff and live verification, export `patched.go`.
- Simple organised light UI. On a failed patch request the stale diff
  is cleared, so a new file is never compared with an old patch.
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
cd backend && go test ./... -count=1   # 36 tests
cd frontend && npm test                # 5 tests (vitest + jsdom)
```

Backend tests include adversarial cases (a backdoor `os/exec` import,
a changed signature, a deleted function, and an adversarial comment
trying to hijack the AI are all rejected), concurrency cases (quota,
verify, and patch handlers under parallel requests), multiple findings
in one file, and three-hunk toggling in any combination. Frontend
tests cover showing a fix, toggling one and two hunks, the export
button, and clearing a stale diff on error. The live Groq test skips
when `GROQ_API_KEY` is not set.

## Budgets

- 10s total per patch request. The repair loop splits the remaining
  time across the attempts left (about 5s + 5s), so a slow first
  attempt cannot starve the second one. The faster
  `openai/gpt-oss-20b` model is used for multi-hunk replies.
- On a Groq 429 rate limit the repair loop stops immediately (no
  instant retry) and returns a short message instead of the raw
  provider response. A single attempt timing out still leaves the
  second attempt its share of the budget.
- Groq replies are read defensively: JSON is extracted from any
  surrounding text or code fences, and double-escaped replacements
  are normalised before verification. The model is told to use only
  the Go standard library in patched code.
- 30 AI requests per minute, shared across concurrent requests
  (mutex-guarded quota).
- 1,000 lines and 1 MB maximum request body.
- Repair loop: at most 2 attempts, then a declared error. A test with
  a slow provider proves both attempts run inside the time budget.

## Known limits / open points

- Detector collects every finding in one run, but checks `Query`,
  `QueryRow`, `Exec` only — no `*Context` variants yet — and does not
  follow variables, so a query built with `fmt.Sprintf` in a variable
  and then passed to `QueryRow` is not detected. Only a direct string
  concatenation or `fmt.Sprintf` inside the call itself is flagged.
  It also flags any non-literal `exec.Command` argument and any
  `math/rand` use in the covered functions.
- The stub provider returns only the first SQL injection patch; the
  Groq provider is asked for one hunk per vulnerability. The verifier
  rejects the whole patch if any finding remains after it.
- `go test -race ./...` passes on Windows with gcc installed via
  MSYS2 (`CGO_ENABLED=1`, gcc on `PATH`); plain `go test ./...`
  also passes.
- The verifier's anti-stub rule needs an original function of 3+ lines;
  it does not reject newly added functions and does not record method
  receivers.
- A hunk with an empty replacement leaves a blank line instead of
  deleting the line.
- The diff view compares lines by position; it is not a full diff
  algorithm.
