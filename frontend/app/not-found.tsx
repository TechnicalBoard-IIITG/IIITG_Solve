import { TerminalPanel } from "./portal-shell";

export default function NotFound() {
  return <main className="page-shell">
    <title>Page not found | IIITGSolve</title>
    <h1 className="page-title">Page not found</h1>
    <TerminalPanel title="error.404"><div className="panel-body">
      <p>This address does not match a page. Check the link or start again from the overview.</p>
      <a className="link-cell" href="/">Back to overview</a>
    </div></TerminalPanel>
  </main>;
}
