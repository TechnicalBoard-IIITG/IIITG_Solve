"use client";

import {recoverUploads} from "./daily/[id]/replay-buffer";
import Notifications from "./notifications";
import EventNotices from "./event-notices";
import { useCallback, useEffect, useState, type FormEvent } from "react";

type Profile = { email: string; csrf: string; division?: string };

export default function SignIn() {
  const [account,setAccount]=useState("");
  const [profile, setProfile] = useState<Profile | null>(null);
  const [mayOpenBank, setMayOpenBank] = useState(false);
  const [mayCloseMonth,setMayCloseMonth]=useState(false);
  const [maySchedule,setMaySchedule]=useState(false);
  const [mayReviewReplays, setMayReviewReplays] = useState(false);
  const [daily,setDaily]=useState<{event_id:string;title:string}|null>(null);
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const refresh = useCallback(async () => {
    const response = await fetch("/api/v1/me", { cache: "no-store" });
    if (response.status === 401) { setProfile(null); return; }
    if (!response.ok) throw new Error("Account details are unavailable.");
    setProfile(await response.json());
    const access = await fetch("/api/v1/me/access", { cache: "no-store" });
    if (access.ok) {
      const { permissions,id,closed_beta } = await access.json();setAccount(id);
      setMayOpenBank(permissions.includes("problem.author") || permissions.includes("problem.review"));
      setMayCloseMonth(permissions.includes("event.manage") || (!closed_beta && ["prize.approve","integrity.review"].some(p => permissions.includes(p))));
      setMaySchedule(permissions.includes("event.manage"));
      setMayReviewReplays(permissions.includes("integrity.review"));
    } else {setMayCloseMonth(false);setMayOpenBank(false);setMaySchedule(false);setMayReviewReplays(false);}
    const today=await fetch("/api/v1/potd/today",{cache:"no-store"});
    const event=today.ok ? await today.json() : null;
    setDaily(event?.state==="open" ? event : null);
  }, []);
  useEffect(() => { refresh().catch(() => setMessage("Account details are unavailable.")); }, [refresh]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setMessage("");
    try {
      const action = profile ? "logout" : sent ? "verify" : "code";
      const response = await fetch("/api/v1/auth/" + action, {
        method: "POST",
        headers: { "Content-Type": "application/json", ...(profile && { "X-CSRF-Token": profile.csrf }) },
        body: JSON.stringify(sent ? { email, code } : { email }),
      });
      if (!response.ok) throw new Error(response.status === 401 ? "Check your code and roster eligibility." : "Sign-in service unavailable. Try again.");
      if (action === "code") {
        setSent(true);
        setMessage("Check your institutional inbox for a code. Use it here within ten minutes.");
      } else {
        setSent(false);
        setCode("");
        await refresh();
      }
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Request failed.");
    } finally { setBusy(false); }
  }
  useEffect(()=>{if(profile && account)return recoverUploads(account,profile.csrf);},[profile,account]);
  return <section aria-label="Student account">
    <form onSubmit={submit}>
      {profile ? <><p>{profile.email} · {profile.division}</p><button disabled={busy}>Sign out</button></> :
        <><label>Institutional email <input required type="email" autoComplete="email" readOnly={sent} value={email} onChange={e => setEmail(e.target.value)} /></label>
          {sent && <p><label>Sign-in code <input required inputMode="numeric" pattern="[0-9]{8}" autoComplete="one-time-code" value={code} onChange={e => setCode(e.target.value)} /></label></p>}
          <button disabled={busy}>{sent ? "Verify code" : "Send sign-in code"}</button>
          {sent && <button type="button" disabled={busy} onClick={() => { setSent(false); setCode(""); setMessage(""); }}>Start again</button>}
        </>}
    </form>
    {profile && <p><a href="/contests">Sunday contests</a></p>}
    {profile && <p><a href="/standings">Monthly division standings</a></p>}
    {profile && mayOpenBank && <p><a href="/problems">Open private problem bank</a></p>}
    {profile && maySchedule && <p><a href="/daily-schedule">Manage daily schedule</a></p>}
    {profile && maySchedule && <p><a href="/event-operations">Manage announcements, incidents and future policies</a></p>}
    {profile && mayReviewReplays && <p><a href="/replay-review">Review editor recordings</a></p>}
    {profile && <p><a href="/integrity">Integrity cases and notices</a></p>}
    {profile && mayCloseMonth && <p><a href="/championship">Championship closure</a></p>}
    {profile && <p><a href="/profile">My history and championship winners</a></p>}
    {profile && <p><a href="/archive">Event archive and practice</a></p>}
    {profile && maySchedule && <p><a href="/operations-health">Operational health</a></p>}
    {profile && <Notifications key={profile.email}/>}
    {profile && <EventNotices/>}
    {profile && daily && <p>Today’s problem · <a href={"/daily/"+daily.event_id}>{daily.title}</a></p>}
    <p role="status">{message}</p>
  </section>;
}
