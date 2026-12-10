interface DiffViewProps {
  original: string;
  patched: string;
}

// DiffView يعرض الكود الأصلي والمُصلَح جنبًا إلى جنب، سطرًا بسطر،
// ويظلل الأسطر التي تغيرت. مقارنة بسيطة بالموضع، وليست خوارزمية Diff كاملة.
export default function DiffView({ original, patched }: DiffViewProps) {
  const origLines = original.split("\n");
  const patchedLines = patched.split("\n");
  const count = Math.max(origLines.length, patchedLines.length);
  const rows = [];
  for (let i = 0; i < count; i++) {
    const o = origLines[i] ?? "";
    const p = patchedLines[i] ?? "";
    const changed = o !== p;
    rows.push(
      <div
        key={i}
        style={{ display: "flex", background: changed ? "#fff3cd" : "transparent" }}
      >
        <span
          style={{ width: "32px", textAlign: "right", paddingRight: "8px", color: "#888" }}
        >
          {i + 1}
        </span>
        <span style={{ flex: 1, whiteSpace: "pre-wrap", fontFamily: "monospace" }}>{o}</span>
        <span style={{ flex: 1, whiteSpace: "pre-wrap", fontFamily: "monospace" }}>{p}</span>
      </div>,
    );
  }
  return (
    <div>
      <div style={{ display: "flex", fontWeight: "bold" }}>
        <span style={{ width: "32px" }} />
        <span style={{ flex: 1 }}>Original</span>
        <span style={{ flex: 1 }}>Patched</span>
      </div>
      {rows}
    </div>
  );
}
