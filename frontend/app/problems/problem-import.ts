function problemSource(value: string) {
  const invalid = new Error("Use an HTTPS problem link from leetcode.com or codeforces.com.");
  if (!URL.canParse(value)) throw invalid;
  const url = new URL(value);
  if (url.protocol !== "https:" || url.port || url.username || url.password) throw invalid;
  const host = url.hostname.replace(/^www\./, "");
  const path = url.pathname.replace(/\/$/, "");
  if (host === "leetcode.com" && /^\/problems\/[a-z0-9]+(?:-[a-z0-9]+)*(?:\/description)?$/.test(path)) {
    return { leetcode: true, provenance: "https://leetcode.com" + path.replace(/\/description$/, "") + "/" };
  }
  if (host === "codeforces.com" && /^\/(?:problemset\/problem\/\d+|contest\/\d+\/problem)\/[a-z][a-z0-9]*$/i.test(path)) {
    return { leetcode: false, provenance: "https://codeforces.com" + path };
  }
  throw invalid;
}

// Use the plain text copied by the setter. Neither source HTML nor remote requests are needed.
export function parseProblem(url: string, text: string) {
  const { leetcode, provenance } = problemSource(url);
  if (text.length > 131072) throw new Error("Copy only the title, statement, constraints and examples.");
  const lines = text.replace(/\r\n?/g, "\n").replace(/\u00a0/g, " ").trim().split("\n");
  const heading = lines.shift()!.trim();
  const title = heading.replace(leetcode ? /^\d+\.\s*/ : /^[a-z]\d*\.\s*/i, "");
  const difficulty = leetcode && lines.find(line => /^(easy|medium|med\.|hard)$/i.test(line.trim()))?.trim().toLowerCase();
  const body = lines.join("\n");
  const time = !leetcode && body.match(/time limit per test\s*(\d+(?:\.\d+)?)\s*seconds?/i);
  const memory = !leetcode && body.match(/memory limit per test\s*(\d+)\s*megabytes?/i);
  const constraints = body.match(/^Constraints\s*:\s*([\s\S]*)/im)?.[1]?.trim();
  const exampleHeader = leetcode ? /^Example(?: +\d+)? *:/im : /^Examples? *:? *$/im;
  const start = body.search(exampleHeader);
  let statement = (start < 0 ? body : body.slice(0, start)).split(/^Constraints\s*:/im)[0].trim();
  if (leetcode) {
    statement = statement.replace(/^(?:(?:easy|medium|med\.|hard|solved|topics|companies|premium lock icon|hint)\s*\n)+/i, "").trim();
  } else {
    statement = statement.replace(/^(?:time limit per test[\s\S]*?\n)?output\s*standard output\s*\n/i, "").trim();
  }
  if (!title || !statement) throw new Error("Copy the title on its own line, followed by the problem statement.");
  if (new TextEncoder().encode(title).length > 160) throw new Error("Shorten the title to 160 bytes.");

  const cases = [];
  if (start >= 0) {
    const samples = body.slice(start).split(/^(?:Constraints\s*:|Note *:? *$|Follow-up\s*:)/im)[0];
    // Codeforces can copy the button label next to Input and Output, or on its own line.
    const pairs = leetcode
      ? samples.split(/^Example(?: +\d+)? *:/im).slice(1)
      : samples.split(/^input *(?:copy)? *$/im).slice(1);
    for (const sample of pairs) {
      const [input, expected] = leetcode
        ? sample.trim().replace(/^Input\s*:/i, "").split(/^Explanation\s*:/im)[0].split(/^Output\s*:/im)
        : sample.replace(/^copy *$/gim, "").split(/^output *(?:copy)? *$/im);
      if (!input?.trim() || !expected?.trim()) throw new Error("Check each copied example for separate Input and Output lines.");
      cases.push({ kind: "example", input: input.trim(), expected: expected.trim() });
    }
    if (!cases.length || cases.length > 62) throw new Error("Include between 1 and 62 complete examples.");
  }
  return {
    title, statement, provenance, cases, interface: leetcode ? "function" : "stdin",
    ...(difficulty && { difficulty: difficulty === "med." ? "medium" : difficulty }),
    ...(constraints && { constraints }),
    ...(time && memory && { limits: { time_ms: Math.round(Number(time[1]) * 1000), memory_mib: Number(memory[1]) } }),
  };
}
