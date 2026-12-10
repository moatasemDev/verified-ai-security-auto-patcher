export interface Hunk {
  id: string;
  startLine: number;
  endLine: number;
  replacement: string;
}

export interface PatchResponse {
  hunks: Hunk[];
  patched: string;
  error?: string;
}

export interface VerifyResponse {
  valid: boolean;
  patched: string;
  error?: string;
}

const API_URL = "http://localhost:8080";

async function postJSON<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(`server error: ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export function requestPatch(code: string): Promise<PatchResponse> {
  return postJSON<PatchResponse>("/api/patch", { code });
}

export function requestVerify(code: string, hunks: Hunk[]): Promise<VerifyResponse> {
  return postJSON<VerifyResponse>("/api/verify", { code, hunks });
}