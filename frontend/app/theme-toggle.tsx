"use client";

import { useEffect, useState } from "react";
import { readAppearance, setPreference } from "./appearance";

export default function ThemeToggle() {
  const [prefs, setPrefs] = useState<ReturnType<typeof readAppearance>>();
  useEffect(() => setPrefs(readAppearance()), []);
  const dark = prefs?.theme !== "light";
  function change(key: keyof ReturnType<typeof readAppearance>, value: string) {
    setPreference(key, value);
    setPrefs(readAppearance());
  }
  return <div className="appearance">
    <button type="button" role="switch" aria-label="Dark mode" aria-checked={dark}
      title={dark ? "Switch to light mode" : "Switch to dark mode"}
      onClick={() => change("theme", dark ? "light" : "dark")}>
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
        <circle cx="12" cy="12" r="9" /><path d="M12 3a9 9 0 0 1 0 18Z" fill="currentColor"/>
      </svg>
    </button>
    <details onBlur={e => {
      if (!e.currentTarget.contains(e.relatedTarget)) e.currentTarget.open = false;
    }} onKeyDown={e => {
      if (e.key === "Escape") {
        e.currentTarget.open = false;
        e.currentTarget.querySelector("summary")?.focus();
      }
    }}>
      <summary aria-label="Font settings" title="Font settings">Aa</summary>
      <div className="font-menu">
        <label>Interface font
          <select aria-label="Interface font" value={prefs?.font ?? "system"} onChange={e => change("font", e.target.value)}>
            <option value="system">System</option><option value="mono">Monospace</option><option value="serif">Serif</option>
          </select>
        </label>
        <label>Code font
          <select aria-label="Code font" value={prefs?.codeFont ?? "consolas"} onChange={e => change("codeFont", e.target.value)}>
            <option value="consolas">Consolas</option><option value="courier">Courier New</option>
          </select>
        </label>
      </div>
    </details>
  </div>;
}
