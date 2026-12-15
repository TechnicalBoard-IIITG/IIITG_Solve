"use client";

import { useEffect, useState } from "react";

export default function ThemeToggle() {
  const [light, setLight] = useState(false);
  useEffect(() => setLight(document.documentElement.dataset.theme === "light"), []);
  return <button className="theme-toggle" type="button" aria-label={`Switch to ${light ? "dark" : "light"} mode`} onClick={() => {
    const next = light ? "dark" : "light";
    document.documentElement.dataset.theme = next;
    try { localStorage.setItem("iiitgsolve:theme", next); } catch { /* Theme remains active for this visit. */ }
    setLight(!light);
  }}>{light ? "◐ Dark mode" : "◐ Light mode"}</button>;
}
