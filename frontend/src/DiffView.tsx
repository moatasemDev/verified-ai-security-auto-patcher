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
        style={{
          display: "flex",
          fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace",
          fontSize: "13px",
          lineHeight: 1.6,
        }}
      >
        <span
          style={{
            width: "36px",
            flexShrink: 0,
            textAlign: "right",
            paddingRight: "8px",
            color: "#656d76",
            userSelect: "none",
          }}
        >
          {i + 1}
        </span>
        <span
          style={{
            flex: 1,
            minWidth: 0,
            whiteSpace: "pre-wrap",
            wordBreak: "break-word",
            padding: "0 10px",
            background: changed ? "#ffebe9" : "#ffffff",
            color: "#1f2328",
            borderRight: "1px solid #d0d7de",
          }}
        >
          {o || " "}
        </span>
        <span
          style={{
            flex: 1,
            minWidth: 0,
            whiteSpace: "pre-wrap",
            wordBreak: "break-word",
            padding: "0 10px",
            background: changed ? "#dafbe1" : "#ffffff",
            color: "#1f2328",
          }}
        >
          {p || " "}
        </span>
      </div>,
    );
  }
  return (
    <div
      style={{
        border: "1px solid #d0d7de",
        borderRadius: "6px",
        overflow: "hidden",
        background: "#ffffff",
      }}
    >
      <div
        style={{
          display: "flex",
          fontWeight: 600,
          fontSize: "13px",
          color: "#1f2328",
          background: "#f6f8fa",
          borderBottom: "1px solid #d0d7de",
          padding: "8px 0",
        }}
      >
        <span style={{ width: "36px", flexShrink: 0 }} />
        <span style={{ flex: 1, padding: "0 10px" }}>Original</span>
        <span style={{ flex: 1, padding: "0 10px" }}>Patched</span>
      </div>
      {rows}
    </div>
  );
}
