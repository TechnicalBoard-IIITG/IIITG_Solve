"use client";

import { useEffect, useState } from "react";
import ProblemFields, { initialManifest } from "./problem-fields";
type Version = { id: string; draft_id: string; revision: number; state: string };
async function request(path: string, csrf?: string, body?: unknown) {
  const response = await fetch("/api/v1/" + path, csrf ? {
    method: "POST", headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
    body: JSON.stringify(body ?? {}),
  } : { cache: "no-store" });
  if (!response.ok) throw new Error((await response.text()).trim() || "Request failed");
  return response.json();
}
function encodeFile(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(new Error("Could not read the program file."));
    reader.onload = () => resolve(String(reader.result).split(",")[1]);
    reader.readAsDataURL(file);
  });
}

export default function ProblemBank() {
  const [csrf, setCsrf] = useState("");
  const [grants, setGrants] = useState<string[]>([]);
  const [versions, setVersions] = useState<Version[]>([]);
  const [version, setVersion] = useState<Version | null>(null);
  const [draft, setDraft] = useState("");
  const [ownDrafts, setOwnDrafts] = useState<string[]>([]);
  const [manifest, setManifest] = useState(initialManifest);
  const [dirty, setDirty] = useState(false);
  const [programs, setPrograms] = useState({ reference_wasm: "", oracle_wasm: "" });
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const setter = grants.includes("problem.author");
  const reviewer = grants.includes("problem.review");
  const refresh = async () => setVersions(await request("admin/versions"));
  useEffect(() => {
    (async () => {
      const me = await request("me");
      const access = await request("me/access");
      setCsrf(me.csrf); setGrants(access.permissions);
      if (access.permissions.includes("problem.author")) setOwnDrafts(await request("admin/drafts"));
      await refresh();
    })().catch(() => setMessage("Sign in with a setter or reviewer account to open the problem bank."));
  }, []);
  async function work(fn: () => Promise<void>) {
    setBusy(true); setMessage("");
    try { await fn(); } catch (err) { setMessage(err instanceof Error ? err.message : "Request failed"); }
    finally { setBusy(false); }
  }
  async function open(id: string) {
    const item = await request("admin/versions/" + id);
    const { reference_wasm, oracle_wasm, ...fields } = item.package;
    setManifest(fields); setDirty(false); setPrograms({ reference_wasm, oracle_wasm });
    setVersion(item); setDraft(item.draft_id);
    setMessage(item.report ? item.report.message : "");
  }
  async function save() {
    const fields = {...manifest,topics:manifest.topics.map(topic => topic.trim())};
    if (!fields.title || !programs.reference_wasm || !programs.oracle_wasm) throw new Error("Enter a title and attach both programs.");
    let id = draft;
    if (!id) { id = (await request("admin/drafts", csrf, { statement: fields.title })).id; setDraft(id); setOwnDrafts(ids => [...ids, id]); }
    const saved = await request("admin/drafts/" + id + "/versions", csrf, { ...fields, ...programs });
    await refresh(); await open(saved.id);
  }
  async function act(action: string) {
    if (!version) return;
    await request("admin/versions/" + version.id + "/" + action, csrf);
    await refresh(); await open(version.id);
  }
  return <main style={{ maxWidth: "58rem" }}>
    <a href="/">Student account</a><h1>Private problem bank</h1>
    {(setter || reviewer) && <fieldset disabled={busy} style={{ border: 0, padding: 0 }}>
      {setter && <p><label>Authoring draft <select value={ownDrafts.includes(draft) ? draft : ""} onChange={e => {
        const id=e.target.value;
        void work(async () => {
          const statement=id ? (await request("admin/drafts/"+id)).statement : "";
          setVersion(null); setDraft(id); setPrograms({reference_wasm:"",oracle_wasm:""});
          setManifest({...initialManifest,statement}); setDirty(false);
        });
      }}><option value="">New problem</option>{ownDrafts.map(id => <option key={id}>{id}</option>)}</select></label></p>}
      <label>Saved versions <select value={version?.id ?? ""} onChange={e => {
        const id = e.target.value;
        if (id) void work(() => open(id));
        else { setVersion(null); setDraft(""); setManifest(initialManifest); setDirty(false); setPrograms({ reference_wasm:"", oracle_wasm:"" }); setMessage(""); }
      }}><option value="">Select a version or start a problem</option>
        {versions.map(v => <option key={v.id} value={v.id}>{v.draft_id.slice(0,8)} · revision {v.revision} · {v.state}</option>)}
      </select></label>
      {(setter || version) && <ProblemFields value={manifest} readOnly={!setter || (!!version && !ownDrafts.includes(draft))}
        onChange={next => {setManifest(next);setDirty(true);}}/>}
      {setter && (!version || ownDrafts.includes(draft)) && <>
        {(["reference_wasm","oracle_wasm"] as const).map(key => <p key={key}><label>{key === "reference_wasm" ? "Reference solution" : "Brute-force oracle"} (WASI .wasm)
          <input type="file" accept=".wasm" onChange={e => { const file=e.target.files?.[0]; if(file) void work(async () => {
            const encoded = await encodeFile(file); setDirty(true); setPrograms(current => ({...current,[key]:encoded}));
          }); }}/></label></p>)}
        <button onClick={() => void work(save)}>Save immutable revision</button>
      </>}
      {version && <p>Saved revision {version.revision} · {version.state}</p>}
      {version && <button onClick={() => void work(async () => {
        const saved = await request("admin/versions/"+version.id);
        const url=URL.createObjectURL(new Blob([JSON.stringify(saved.package,null,2)],{type:"application/json"}));
        const link=document.createElement("a"); link.href=url; link.download="problem-revision-"+version.revision+".json"; link.click();
        setTimeout(() => URL.revokeObjectURL(url),1000);
      })}>Download saved package for review</button>}
      {version?.state === "draft" && <button disabled={dirty} onClick={() => void work(() => act("validate"))}>Validate saved revision</button>}
      {reviewer && version?.state === "validated" && !ownDrafts.includes(draft) && <button onClick={() => void work(() => act("approve"))}>Approve saved revision for scheduling</button>}
    </fieldset>}
    <p role="status">{message}</p>
  </main>;
}
