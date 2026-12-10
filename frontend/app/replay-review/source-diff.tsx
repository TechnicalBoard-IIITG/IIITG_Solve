export default function SourceDiff({ before, after }: { before: string; after: string }) {
  const oldLines = before.split("\n");
  const newLines = after.split("\n");
  let start = 0;
  while (start < oldLines.length && start < newLines.length && oldLines[start] === newLines[start]) start++;
  let oldEnd = oldLines.length;
  let newEnd = newLines.length;
  while (oldEnd > start && newEnd > start && oldLines[oldEnd - 1] === newLines[newEnd - 1]) {
    oldEnd--;
    newEnd--;
  }
  return <section aria-label="Source diff">
    <h3>Source diff</h3>
    {oldEnd === start && newEnd === start ? <p>No source changes.</p> : <>
      <p>Changes from line {start + 1}</p>
      <pre style={{ overflow: "auto", maxHeight: "18rem" }}>
        {oldLines.slice(start, oldEnd).map((line, index) => <del key={"old" + index} style={{ display: "block", backgroundColor: "#ffdddd", color: "#421416" }}>− {line}</del>)}
        {newLines.slice(start, newEnd).map((line, index) => <ins key={"new" + index} style={{ display: "block", backgroundColor: "#dbf5e3", color: "#123c23", textDecoration: "none" }}>+ {line}</ins>)}
      </pre>
    </>}
  </section>;
}
