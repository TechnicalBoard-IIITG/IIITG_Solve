"use client";

import {recoverUploads} from "./daily/[id]/replay-buffer";
import Notifications from "./notifications";
import EventNotices from "./event-notices";
import { TerminalPanel } from "./portal-shell";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { errorText } from "./use-report";

type Access = { id: string; permissions: string[]; closed_beta: boolean };
type Profile = { email: string; csrf: string; division?: string; access?: Access };

function StaffTools({ permissions, closed_beta }: Access) {
  const author = permissions.includes("problem.author");
  const reviewer = permissions.includes("problem.review");
  const schedule = permissions.includes("event.manage");
  const replays = permissions.includes("integrity.review");
  const championship = schedule || (!closed_beta && (replays || permissions.includes("prize.approve")));
  if (!author && !reviewer && !schedule && !replays && !championship) return null;

  return <TerminalPanel title={author ? "Problem management" : reviewer ? "Problem review" : "Staff tools"}>
    <div className="panel-body">
      {(author || reviewer) && <p>Before publication, a second person checks the statement, tests and expected answers. The online judge checks student submissions.</p>}
      <nav className="staff-links" aria-label="Staff tools">
        {(author || reviewer) && <a href="/problems" className="primary-link">
          {author && reviewer ? "Create or review problems" : author ? "Create problem" : "Review problems"} <span aria-hidden="true">→</span>
        </a>}
        {schedule && <a href="/daily-schedule">Daily schedule</a>}
        {schedule && <a href="/event-operations">Event operations</a>}
        {replays && <a href="/replay-review">Replay review</a>}
        {championship && <a href="/championship">Championship closure</a>}
        {schedule && <a href="/operations-health">System health</a>}
      </nav>
    </div>
  </TerminalPanel>;
}

export default function SignIn() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [loading, setLoading] = useState(true);
  const [dailyFailed,setDailyFailed]=useState(false);
  const [daily,setDaily]=useState<{event_id:string;title:string}|null>(null);
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [noticeCount, setNoticeCount] = useState<number | null>(null);
  const refresh = useCallback(async () => {
    const response = await fetch("/api/v1/me", { cache: "no-store" });
    if (response.status === 401) { setProfile(null); return; }
    if (!response.ok) throw new Error("Account details are unavailable.");
    const me = await response.json();
    const access = await fetch("/api/v1/me/access", { cache: "no-store" });
    setProfile({ ...me, access: access.ok ? await access.json() : undefined });
    const today=await fetch("/api/v1/potd/today",{cache:"no-store"});
    const event=today.ok ? await today.json() : null;
    setDaily(event?.state==="open" ? event : null);
    setDailyFailed(!today.ok);
  }, []);
  const [failed, setFailed] = useState(false);
  const start = useCallback(() => {
    setLoading(true); setFailed(false);
    refresh().catch(() => setFailed(true)).finally(() => setLoading(false));
  }, [refresh]);
  useEffect(start, [start]);
  useEffect(() => {
    const onAuthChanged = () => refresh().then(() => setFailed(false)).catch(() => setMessage("Account details are unavailable."));
    window.addEventListener("iiitgsolve:auth-changed", onAuthChanged);
    return () => window.removeEventListener("iiitgsolve:auth-changed", onAuthChanged);
  }, [refresh]);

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
        setMessage("If this address is on the roster, a code is on its way. Codes are valid for 10 minutes.");
      } else {
        setSent(false);
        setCode("");
        await refresh();
        window.dispatchEvent(new Event("iiitgsolve:auth-changed"));
      }
    } catch (error) {
      setMessage(errorText(error, "Request failed."));
    } finally { setBusy(false); }
  }
  useEffect(()=>{if(profile?.access)return recoverUploads(profile.access.id,profile.csrf);},[profile]);
  if (loading || failed) return <section className="account-card" aria-label="Student account">
    <p role="status">{loading ? "Loading your account…" : "Account details are unavailable. Check your connection and try again."}</p>
    {failed && <button type="button" onClick={start}>Try again</button>}
  </section>;
  return <section className="account-card" aria-label="Student account">
    {!profile ? <div className="signin-shell">
      <div className="dashboard-panel signin-panel">
        <div className="dashboard-panel-title"><span aria-hidden="true">›_</span><b>{sent ? "auth.verify" : "auth.sign-in"}</b><small>{sent ? "02 / 02" : "01 / 02"}</small></div>
        <div className="signin-body">
          <h2>{sent ? "Enter your code" : "Sign in to IIITGSolve"}</h2>
          <p className="signin-subtitle">{sent ? "Check your inbox for the eight-digit code." : "Request a code with your institutional email."}</p>
          <form onSubmit={submit} className="signin-form">
            <label>Institutional email <input required type="email" autoComplete="email" placeholder="you@iiitg.ac.in" readOnly={sent} value={email} onChange={e => setEmail(e.target.value)} /></label>
            {sent && <label>Sign-in code <input required inputMode="numeric" pattern="[0-9]{8}" autoComplete="one-time-code" placeholder="8 digits" value={code} onChange={e => setCode(e.target.value)} /></label>}
            <div className="signin-actions">
              <button disabled={busy}>{sent ? "Verify code →" : "Send sign-in code →"}</button>
              {sent && <button type="button" className="link-button" disabled={busy} onClick={() => { setSent(false); setCode(""); setMessage(""); }}>Change email</button>}
            </div>
            <p role="status">{message}</p>
          </form>
        </div>
      </div>
    </div> : <>
      <div className="dashboard-grid">
        <div className="dashboard-primary">
          {profile.access && <StaffTools {...profile.access} />}
          <section className="dashboard-panel daily-panel">
            <div className="dashboard-panel-title"><span aria-hidden="true">›_</span><b>daily.problem</b><small>01</small></div>
            <div className="daily-content"><div><div className="daily-status">STATUS <b>{daily ? "OPEN" : dailyFailed ? "UNKNOWN" : "IDLE"}</b></div><h2>{daily ? daily.title : dailyFailed ? "Unable to check today’s problem" : "No problem open today"}</h2><p>{daily ? "Your daily challenge is ready. Submit before the deadline." : dailyFailed ? "Reload the page to try again." : "Practise a past problem while you wait for the next release."}</p><a className="primary-link" href={daily ? "/daily/"+daily.event_id : "/archive"}>{daily ? "Open today’s problem" : "Browse archive"}<span>→</span></a></div><div className="terminal-art" aria-hidden="true"><svg viewBox="0 0 213 161" width="213" height="161" fill="none"><g className="terminal-dots">{[0,17,34,51,68,85,102,119,136,153].flatMap(y=>[0,15,30,45,60,75,90,105,120,135,150,165,180,195,210].map(x=><rect key={`d-${x}-${y}`} x={x} y={y} width="2" height="2" fill="currentColor"/>))}</g><g className="terminal-prompt" transform="translate(31,22)">{[ [1,5],[13,5],[13,17],[25,17],[25,29],[37,29],[37,41],[49,41],[49,53],[61,53],[37,65],[49,65],[25,77],[37,77],[13,89],[25,89],[1,101],[13,101] ].map(([x,y],i)=><rect key={`a-${i}`} x={x} y={y} width="10" height="10" fill="var(--accent)"/>)}{[85,97,109,121,133,145].flatMap(x=>[89,101].map(y=><rect key={`b-${x}-${y}`} x={x} y={y} width="10" height="10" fill="var(--link)"/>))}</g></svg></div></div>
          </section>
          <section className="dashboard-panel quick-panel">
            <div className="dashboard-panel-title"><span aria-hidden="true">›_</span><b>quick.links</b><small>03</small></div>
            <div className="quick-list">
              <a href="/contests"><span>01</span><b>Sunday contests</b><small>Register and view results</small><strong>→</strong></a>
              <a href="/standings"><span>02</span><b>Division standings</b><small>Check this month’s rankings</small><strong>→</strong></a>
              <a href="/profile"><span>03</span><b>My history</b><small>Review past attempts and streaks</small><strong>→</strong></a>
            </div>
          </section>
        </div>
        <aside className="dashboard-aside">
          <div className="dashboard-panel inbox-panel"><div className="dashboard-panel-title"><span aria-hidden="true">›_</span><b>inbox</b>{noticeCount !== null && <small>{noticeCount} active</small>}</div><div className="inbox-content"><p className="inbox-command"><b>$</b> notices --unread</p><Notifications key={profile.email} onCount={setNoticeCount}/></div></div>
          <div className="dashboard-panel session-panel"><div className="dashboard-panel-title"><span aria-hidden="true">›_</span><b>session</b></div><dl><dt>account</dt><dd>{profile.email}</dd><dt>division</dt><dd>{profile.division ? profile.division.charAt(0).toUpperCase() + profile.division.slice(1) : "Student"}</dd><dt>timezone</dt><dd>Asia/Kolkata</dd></dl><a href="/profile">View profile →</a></div>
          <EventNotices/>
        </aside>
      </div>
      <p className="account-message" role="status">{message}</p>
      <footer className="dashboard-footer"><span>~/overview</span><span>IIIT Guwahati / IST</span></footer>
    </>}
  </section>;
}
