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

  it("shows export button after a successful fix", async () => {
    render(<App />);
    fireEvent.click(screen.getByText("Fix with AI"));
    await waitFor(() => expect(screen.getByText(/Export patched file/)).toBeTruthy());
  });

  it("clears stale diff and shows error when patch fails", async () => {
    render(<App />);
    fireEvent.click(screen.getByText("Fix with AI"));
    await waitFor(() => expect(screen.getByText(/Export patched file/)).toBeTruthy());

    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        json: async () => ({
          hunks: [],
          patched: "",
          error: "ai: groq rate limit, wait 30 seconds and try shorter code",
        }),
      })),
    );

    fireEvent.click(screen.getByText("Fix with AI"));
    await waitFor(() => expect(screen.getByText(/rate limit/)).toBeTruthy());
    expect(screen.queryByText(/Export patched file/)).toBeNull();
    expect(screen.queryByText(/SQLInjection-1/)).toBeNull();
  });

  it("toggles two hunks independently", async () => {
    const twoHunks = {
      hunks: [
        {
          id: "SQLInjection-1",
          startLine: 4,
          endLine: 4,
          replacement: "\tdb.QueryRow(\"SELECT name FROM users WHERE id = ?\", id)",
        },
        {
          id: "SQLInjection-2",
          startLine: 8,
          endLine: 8,
          replacement: "\tdb.QueryRow(\"SELECT name FROM admins WHERE id = ?\", id)",
        },
      ],
      patched: patchResponse.patched,
    };
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init?: { body?: string }) => {
        if (url.endsWith("/api/patch")) {
          return { ok: true, json: async () => twoHunks };
        }
        const body = init?.body ? JSON.parse(init.body) : { hunks: [] };
        const valid = body.hunks.length === 2;
        return {
          ok: true,
          json: async () => ({
            valid,
            patched: patchResponse.patched,
            error: valid ? undefined : "1 finding(s) still present after the patch",
          }),
        };
      }),
    );

    render(<App />);
    fireEvent.click(screen.getByText("Fix with AI"));
    const boxes = await screen.findAllByRole("checkbox");
    expect(boxes.length).toBe(2);

    fireEvent.click(boxes[0]);
    await waitFor(() => expect(screen.getByText(/Invalid combination/)).toBeTruthy());

    fireEvent.click(boxes[0]);
    await waitFor(() => expect(screen.getByText(/Valid patch/)).toBeTruthy());
  });
});