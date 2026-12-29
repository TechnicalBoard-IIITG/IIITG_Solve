const labels: Record<string, string> = {
  queued: "Queued for judging", AC: "Accepted", WA: "Wrong answer", CE: "Compilation error",
  RE: "Runtime error", TLE: "Time limit exceeded", MLE: "Memory limit exceeded",
  OLE: "Output limit exceeded", IE: "Judge error",
};

export function verdictLabel(state: string) {
  return labels[state] ?? state;
}

export function verdictClass(state: string) {
  if (state === "AC") return "verdict-good";
  return state === "queued" ? "verdict-accent" : "verdict-bad";
}
