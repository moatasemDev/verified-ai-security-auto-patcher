import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import App from "./App";

const patchResponse = {
  hunks: [
    {
      id: "SQLInjection-1",
      startLine: 4,
      endLine: 4,
      replacement: "\tdb.QueryRow(\"SELECT name FROM users WHERE id = ?\", id)",
    },
  ],
  patched:
    "package main\n\nfunc GetUser(id string) {\n\tdb.QueryRow(\"SELECT name FROM users WHERE id = ?\", id)\n}",
};

describe("App", () => {
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  beforeEach(() => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init?: { body?: string }) => {
        if (url.endsWith("/api/patch")) {
          return { ok: true, json: async () => patchResponse };
        }
        const body = init?.body ? JSON.parse(init.body) : { hunks: [] };
        const valid = body.hunks.length > 0;
        return { ok: true, json: async () => ({ valid, patched: patchResponse.patched }) };
      }),
    );
  });

  it("shows the fix after clicking Fix with AI", async () => {
    render(<App />);
    fireEvent.click(screen.getByText("Fix with AI"));
    await waitFor(() => expect(screen.getByText(/SQLInjection-1/)).toBeTruthy());
  });

  it("shows invalid when the only hunk is toggled off", async () => {
    render(<App />);
    fireEvent.click(screen.getByText("Fix with AI"));
    const box = await screen.findByRole("checkbox");
    fireEvent.click(box);
    await waitFor(() => expect(screen.getByText(/Invalid combination/)).toBeTruthy());
  });
});