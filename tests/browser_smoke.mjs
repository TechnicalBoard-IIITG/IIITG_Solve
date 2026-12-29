// Started by browser_smoke.py. Talks to the browser's DevTools protocol directly, so it needs no package.
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";

const { SITE, MAIL, CHROME, EVENT, STUDENT, STAFF, REVIEWER } = process.env;
const profile = await mkdtemp(join(tmpdir(), "iiitgsolve-smoke-"));
const chrome = spawn(CHROME, ["--headless=new", "--remote-debugging-port=0", "--no-first-run", "--user-data-dir=" + profile, "about:blank"], { stdio: "ignore" });
const exited = new Promise(resolve => chrome.once("exit", resolve));

async function until(what, check, ms = 20000) {
  const end = Date.now() + ms;
  for (;;) {
    const value = await check();
    if (value) return value;
    if (Date.now() > end) throw new Error("Timed out waiting for " + what);
    await sleep(150);
  }
}

let socket, session, next = 0;
const waiting = new Map(), crashes = [];
function send(method, params = {}) {
  const id = ++next;
  socket.send(JSON.stringify({ id, method, params, sessionId: session }));
  return new Promise((resolve, reject) => waiting.set(id, { resolve, reject }));
}
async function run(expression) {
  const { result, exceptionDetails } = await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
  if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text);
  return result.value;
}
// A page that is still loading has no usable context yet, so treat that as "not ready".
const see = (what, expression) => until(what, () => run(expression).catch(() => false));
const button = text => `[...document.querySelectorAll("button")].find(b => b.offsetParent && !b.disabled && b.textContent.trim().startsWith(${JSON.stringify(text)}))`;
async function click(text) {
  await see("button " + text, `!!${button(text)}`);
  await run(`${button(text)}.click()`);
}
async function type(selector, text) {
  await see(selector, `!!document.querySelector(${JSON.stringify(selector)})`);
  await run(`(e => { e.focus(); e.select(); })(document.querySelector(${JSON.stringify(selector)}))`);
  await send("Input.insertText", { text });
}
async function open(path) {
  await send("Page.navigate", { url: SITE + path });
  await see(path, `location.pathname === ${JSON.stringify(path)} && document.readyState === "complete" && !!document.querySelector("h1")`);
}
const size = width => send("Emulation.setDeviceMetricsOverride", { width, height: 850, deviceScaleFactor: 1, mobile: width < 500 });

async function signIn(email) {
  await send("Network.clearBrowserCookies");
  await send("Page.navigate", { url: SITE + "/" });
  const asked = Date.now();
  await type("input[type=email]", email);
  await click("Send");
  const code = await until("sign-in email", async () => {
    const { messages } = await (await fetch(MAIL + "/api/v1/messages")).json();
    const mail = messages.find(m => m.To.some(to => to.Address === email) && Date.parse(m.Created) > asked - 2000);
    return mail && (await (await fetch(MAIL + "/api/v1/message/" + mail.ID)).json()).Text.match(/code is (\d{8})/)[1];
  });
  await type("input[autocomplete=one-time-code]", code);
  await click("Verify");
  await see("account " + email, `document.querySelector(".header-account")?.textContent === ${JSON.stringify(email)}`);
}

async function checkHome(email) {
  await signIn(email);
  await see("daily panel", `!!document.querySelector(".daily-panel")`);
  const tools = 'nav[aria-label="Staff tools"]';
  if (email === STUDENT) {
    assert.ok(await run(`document.querySelector(".dashboard-panel").matches(".daily-panel") &&
      !document.querySelector('${tools}')`), "student sees the daily challenge first and no staff tools");
    return;
  }
  await see("staff tools", `!!document.querySelector('${tools}')`);
  for (const width of [1440, 390]) {
    await size(width);
    const home = await run(`(() => {
      const nav = document.querySelector('${tools}');
      return { first: nav.getBoundingClientRect().top < document.querySelector(".daily-panel").getBoundingClientRect().top,
        bank: nav.querySelector('a[href="/problems"]')?.innerText,
        schedule: !!nav.querySelector('a[href="/daily-schedule"]') };
    })()`);
    assert.ok(home.first, "staff tools should appear above the daily challenge at " + width);
    assert.ok(home.bank, "problem bank action");
    assert.equal(home.schedule, email === STAFF, "only coordinators see the schedule");
    if (email === REVIEWER) assert.match(home.bank, /review/i);
  }
  await size(1440);
}

async function checkPreferences() {
  const toggle = `document.querySelector('header [role="switch"][aria-label="Dark mode"]')`;
  const font = `document.querySelector('header select[aria-label="Interface font"]')`;
  async function change(theme, value) {
    await run(`${toggle}.focus()`);
    for (const type of ["rawKeyDown", "keyUp"]) {
      await send("Input.dispatchKeyEvent", { type, key: " ", code: "Space", windowsVirtualKeyCode: 32 });
    }
    await see("keyboard theme " + theme, `document.documentElement.dataset.theme === "${theme}"`);
    await run(`(e => { e.value = "${value}"; e.dispatchEvent(new Event("change", { bubbles: true })); })(${font})`);
    await see("font " + value, `document.documentElement.dataset.font === "${value}"`);
  }
  await see("header appearance controls", `!!${toggle} && !!${font}`);
  await change("light", "mono");
  const previous = await run("performance.timeOrigin");
  await send("Page.reload");
  await see("fresh page", `performance.timeOrigin !== ${previous} && document.readyState === "complete" && !!document.querySelector(".header-account")`);
  await see("saved appearance", `document.documentElement.dataset.theme === "light" &&
    document.documentElement.dataset.font === "mono" && ${font}.value === "mono" && ${toggle}.getAttribute("aria-checked") === "false"`);
  await change("dark", "system");
}

async function layouts(paths, navigation) {
  for (const width of [1440, 390]) {
    await size(width);
    for (const path of paths) {
      await open(path);
      await sleep(500); // Let the page's own requests settle before measuring it.
      const page = await run(`({ headings: document.querySelectorAll("h1").length, title: document.title,
        overflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
        nav: document.querySelector(".site-nav")?.getAttribute("aria-label"),
        current: document.querySelector(".site-nav [aria-current=page]")?.getAttribute("href") })`);
      const where = path + " at " + width;
      assert.equal(page.headings, 1, where);
      assert.match(page.title, /IIITGSolve/, where);
      assert.ok(page.overflow <= 0, where + " scrolls sideways by " + page.overflow);
      assert.equal(page.nav, navigation, where);
      assert.equal(page.current, path, where);
    }
  }
  await size(1440);
}

try {
  const port = await until("browser", () => readFile(join(profile, "DevToolsActivePort"), "utf8").then(t => t.split("\n")[0], () => ""));
  const { webSocketDebuggerUrl } = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json();
  socket = new WebSocket(webSocketDebuggerUrl);
  await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
  socket.onmessage = ({ data }) => {
    const message = JSON.parse(data);
    if (message.method === "Runtime.exceptionThrown") crashes.push(message.params.exceptionDetails.exception?.description ?? message.params.exceptionDetails.text);
    const call = waiting.get(message.id);
    if (!call) return;
    waiting.delete(message.id);
    message.error ? call.reject(new Error(message.error.message)) : call.resolve(message.result);
  };
  const { targetId } = await send("Target.createTarget", { url: "about:blank" });
  session = (await send("Target.attachToTarget", { targetId, flatten: true })).sessionId;
  for (const domain of ["Page", "Runtime", "Network"]) await send(domain + ".enable");
  await size(1440);

  await checkHome(STUDENT);
  await layouts(["/", "/contests", "/standings", "/archive", "/profile", "/integrity"], "Student navigation");
  await checkPreferences();
  await open("/problems");
  await see("staff page refusal", `/Sign in with a setter or reviewer account/.test(document.querySelector("main").innerText)`);

  await open("/daily/" + EVENT);
  await click("Accept rules");
  await see("code editor", `!!document.querySelector(".monaco-editor")`);
  await run(`[...document.querySelectorAll("label")].find(l => /Plain text/.test(l.textContent)).querySelector("input").click()`);
  await type("textarea[rows='18']", "n = int(input())\nprint(n * (n + 1) // 2)\n");
  await click("Submit for ranking");
  await see("submission receipt", `/Received .* IST · Receipt /.test(document.querySelector("[aria-label='Ranked submission']").innerText)`);
  await size(390);
  await click("History");
  await see("submission history", `/Receipt /.test(document.querySelector("[aria-label='Problem description']").innerText)`);
  assert.ok(await run(`document.documentElement.scrollWidth <= document.documentElement.clientWidth`), "workspace scrolls sideways at 390");
  await size(1440);
  await open("/");
  await click("Sign out");
  await see("sign-in form", `!!document.querySelector("input[type=email]")`);

  await checkHome(REVIEWER);
  await checkHome(STAFF);
  await layouts(["/daily-schedule", "/problems", "/event-operations", "/operations-health", "/replay-review", "/championship"], "Staff navigation");
  await open("/event-operations");
  await see("event list", `document.querySelectorAll("select")[0]?.options.length > 1`);
  await type("input[name=title]", "Smoke notice");
  await type("textarea[name=body]", "Synthetic announcement");
  await click("Publish");
  await see("published notice", `/Change recorded/.test(document.querySelector("main").innerText)`);
  assert.deepEqual(crashes, [], "uncaught page errors");
} finally {
  socket?.close();
  chrome.kill();
  await exited;
  await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 }).catch(() => {});
}
