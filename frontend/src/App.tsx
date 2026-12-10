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
      style={{ maxWidth: "900px", margin: "0 auto", padding: "16px", fontFamily: "sans-serif" }}
    >
    <h1 style={{ fontSize: "28px", lineHeight: 1.3, textAlign: "center" }}>
  DeepSafer — AI Security Auto-Patcher
</h1>
      <textarea
        value={code}
        onChange={(e) => setCode(e.target.value)}
        rows={10}
        style={{ width: "100%", fontFamily: "monospace" }}
      />
      <button onClick={handleFix} disabled={loading} style={{ marginTop: "8px" }}>
        {loading ? "Fixing..." : "Fix with AI"}
      </button>
      {error && <p style={{ color: "red" }}>{error}</p>}
      {hunks.length > 0 && (
        <div>
          <h2>Fixes</h2>
          {hunks.map((h) => (
            <label key={h.id} style={{ display: "block" }}>
              <input
                type="checkbox"
                checked={!!selected[h.id]}
                onChange={() => toggleHunk(h.id)}
              />
              {h.id} (lines {h.startLine}-{h.endLine})
            </label>
          ))}
        </div>
      )}
      {patched && (
        <div>
          <h2>Diff</h2>
          {valid === true && (
            <p style={{ color: "green" }}>Valid patch — no vulnerabilities remain.</p>
          )}
          {valid === false && (
            <p style={{ color: "red" }}>Invalid combination — vulnerabilities remain.</p>
          )}
          <DiffView original={code} patched={patched} />
          <button onClick={handleExport} style={{ marginTop: "8px" }}>
            Export patched file
          </button>
        </div>
      )}
    </div>
  );
}