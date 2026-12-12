import { useState } from "react";
import { requestPatch, requestVerify } from "./api";
import type { Hunk } from "./api";
import DiffView from "./DiffView";

const exampleCode = `package main\n\nfunc GetUser(id string) {\n\tdb.QueryRow("SELECT name FROM users WHERE id = '" + id + "'")\n}`;

export default function App() {
  const [code, setCode] = useState(exampleCode);
  const [hunks, setHunks] = useState<Hunk[]>([]);
  const [selected, setSelected] = useState<Record<string, boolean>>({});
  const [patched, setPatched] = useState("");
  const [valid, setValid] = useState<boolean | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleFix() {
    setLoading(true);
    setError("");
    try {
      const resp = await requestPatch(code);
      if (resp.error) {
        setError(resp.error);
        setHunks([]);
        setPatched("");
        setValid(null);
        setSelected({});
        return;
      }
      setHunks(resp.hunks);
      const all: Record<string, boolean> = {};
      resp.hunks.forEach((h) => {
        all[h.id] = true;
      });
      setSelected(all);
      setPatched(resp.patched);
      setValid(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : "request failed");
      setHunks([]);
      setPatched("");
      setValid(null);
      setSelected({});
    } finally {
      setLoading(false);
    }
  }

  async function toggleHunk(id: string) {
    const next = { ...selected, [id]: !selected[id] };
    setSelected(next);
    const chosen = hunks.filter((h) => next[h.id]);
    try {
      const resp = await requestVerify(code, chosen);
      setPatched(resp.patched);
      setValid(resp.valid);
      setError(resp.error ?? "");
    } catch (e) {
      setError(e instanceof Error ? e.message : "request failed");
    }
  }

  function handleExport() {
    const blob = new Blob([patched], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "patched.go";
    a.click();
    URL.revokeObjectURL(url);
  }

  return (
    <div
      style={{
        background: "#ffffff",
        color: "#1f2328",
        fontFamily: "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
        minHeight: "100vh",
        padding: "24px 16px 48px",
      }}
    >
      <div style={{ maxWidth: "880px", margin: "0 auto" }}>
        <h1
          style={{
            fontSize: "24px",
            fontWeight: 600,
            lineHeight: 1.25,
            margin: "0 0 8px",
          }}
        >
          DeepSafer — AI Security Auto-Patcher
        </h1>
        <p
          style={{
            margin: "0 0 24px",
            color: "#656d76",
            fontSize: "15px",
            lineHeight: 1.6,
          }}
        >
          Paste insecure Go code, get a verified fix for each vulnerability,
          choose the fixes you want, and export the patched file.
        </p>

        <h2
          style={{
            fontSize: "16px",
            fontWeight: 600,
            margin: "0 0 8px",
            paddingBottom: "8px",
            borderBottom: "1px solid #d0d7de",
          }}
        >
          Go code
        </h2>
        <textarea
          value={code}
          onChange={(e) => setCode(e.target.value)}
          rows={10}
          spellCheck={false}
          style={{
            width: "100%",
            boxSizing: "border-box",
            background: "#ffffff",
            color: "#1f2328",
            border: "1px solid #d0d7de",
            borderRadius: "6px",
            padding: "12px",
            fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace",
            fontSize: "14px",
            lineHeight: 1.6,
          }}
        />
        <div style={{ marginTop: "12px" }}>
          <button
            onClick={handleFix}
            disabled={loading}
            style={{
              background: "#0969da",
              color: "#ffffff",
              border: "1px solid #0969da",
              padding: "8px 16px",
              borderRadius: "6px",
              fontWeight: 500,
              fontSize: "14px",
              cursor: loading ? "wait" : "pointer",
              opacity: loading ? 0.7 : 1,
            }}
          >
            {loading ? "Fixing..." : "Fix with AI"}
          </button>
        </div>
        {error && (
          <p style={{ color: "#cf222e", margin: "12px 0 0" }}>{error}</p>
        )}

        {hunks.length > 0 && (
          <div style={{ marginTop: "24px" }}>
            <h2
              style={{
                fontSize: "16px",
                fontWeight: 600,
                margin: "0 0 8px",
                paddingBottom: "8px",
                borderBottom: "1px solid #d0d7de",
              }}
            >
              Fixes
            </h2>
            {hunks.map((h) => (
              <label
                key={h.id}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "8px",
                  padding: "8px 0",
                  borderBottom: "1px solid #d0d7de",
                  cursor: "pointer",
                  fontSize: "14px",
                }}
              >
                <input
                  type="checkbox"
                  checked={!!selected[h.id]}
                  onChange={() => toggleHunk(h.id)}
                />
                <code style={{ fontWeight: 600 }}>{h.id}</code>
                <span style={{ color: "#656d76" }}>
                  lines {h.startLine}-{h.endLine}
                </span>
              </label>
            ))}
          </div>
        )}

        {patched && (
          <div style={{ marginTop: "24px" }}>
            <h2
              style={{
                fontSize: "16px",
                fontWeight: 600,
                margin: "0 0 8px",
                paddingBottom: "8px",
                borderBottom: "1px solid #d0d7de",
              }}
            >
              Diff
            </h2>
            {valid === true && (
              <p style={{ color: "#1a7f37", margin: "0 0 12px" }}>
                Valid patch — no vulnerabilities remain.
              </p>
            )}
            {valid === false && (
              <p style={{ color: "#cf222e", margin: "0 0 12px" }}>
                Invalid combination — vulnerabilities remain.
              </p>
            )}
            <DiffView original={code} patched={patched} />
            <div style={{ marginTop: "12px" }}>
              <button
                onClick={handleExport}
                style={{
                  background: "#ffffff",
                  color: "#1f2328",
                  border: "1px solid #d0d7de",
                  padding: "8px 16px",
                  borderRadius: "6px",
                  fontWeight: 500,
                  fontSize: "14px",
                  cursor: "pointer",
                }}
              >
                Export patched file
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}