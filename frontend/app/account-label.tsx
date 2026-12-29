"use client";

import { useEffect, useState } from "react";
import { useStaffPage } from "./site-navigation";
import { errorText } from "./use-report";

export function DivisionLabel() {
  const staff = useStaffPage();
  const [division, setDivision] = useState("");
  useEffect(() => {
    const controller = new AbortController();
    const refresh = () => fetch("/api/v1/me", { cache: "no-store", signal: controller.signal })
      .then(response => response.ok ? response.json() : null)
      .then(profile => setDivision(profile?.division ?? ""))
      .catch(() => {});
    refresh();
    window.addEventListener("iiitgsolve:auth-changed", refresh);
    return () => { controller.abort(); window.removeEventListener("iiitgsolve:auth-changed", refresh); };
  }, []);
  const formatted = division ? division.charAt(0).toUpperCase() + division.slice(1) : "";
  if (staff) return <span className="division-label">[ Staff tools ]</span>;
  return formatted ? <span className="division-label">[ {formatted} division ]</span> : null;
}

export default function AccountLabel() {
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  useEffect(() => {
    const controller = new AbortController();
    const refresh = () => fetch("/api/v1/me", { cache: "no-store", signal: controller.signal })
      .then(response => response.ok ? response.json() : null)
      .then(profile => setEmail(profile?.email ?? ""))
      .catch(() => {});
    refresh();
    window.addEventListener("iiitgsolve:auth-changed", refresh);
    return () => { controller.abort(); window.removeEventListener("iiitgsolve:auth-changed", refresh); };
  }, []);
  async function signOut() {
    setBusy(true); setMessage("");
    try {
      const profile = await fetch("/api/v1/me", { cache: "no-store" });
      if (!profile.ok) throw new Error("Session expired.");
      const { csrf } = await profile.json();
      const response = await fetch("/api/v1/auth/logout", { method: "POST", headers: { "X-CSRF-Token": csrf } });
      if (!response.ok) throw new Error("Could not sign out. Try again.");
      setEmail(""); window.dispatchEvent(new Event("iiitgsolve:auth-changed"));
    } catch (error) { setMessage(errorText(error, "Could not sign out.")); }
    finally { setBusy(false); }
  }
  return <div className="header-session">{email ? <><a className="header-account" href="/profile">{email}</a><button className="header-signout" type="button" disabled={busy} onClick={signOut}>Sign out</button></> : <a className="header-account" href="/profile">Student account</a>}{message && <span className="header-error" role="status">{message}</span>}</div>;
}
