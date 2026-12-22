"use client";

import { useEffect, useState } from "react";

export default function ThemeToggle() {
  const [dark, setDark] = useState(true);
  useEffect(() => setDark(document.documentElement.dataset.theme !== "light"), []);
  return (
    <button
      className="theme-toggle"
      type="button"
      role="switch"
      aria-checked={dark}
      aria-label="Dark mode"
      onClick={() => {
        const next = dark ? "light" : "dark";
        document.documentElement.dataset.theme = next;
        try { localStorage.setItem("iiitgsolve:theme", next); } catch { /* Theme remains active for this visit. */ }
        setDark(!dark);
      }}
    >
      {dark ? "◐ Dark mode" : "○ Dark mode"}
    </button>
  );
}
