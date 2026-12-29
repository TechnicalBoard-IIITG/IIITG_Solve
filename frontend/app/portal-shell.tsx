import type { ReactNode } from "react";

export function TerminalPanel({
  title,
  tag,
  children,
  className = "",
}: {
  title: string;
  tag?: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={`dashboard-panel ${className}`.trim()}>
      <div className="dashboard-panel-title">
        <span aria-hidden="true">›_</span>
        <b>{title}</b>
        {tag && <small>{tag}</small>}
      </div>
      {children}
    </section>
  );
}

export default function PortalShell({
  path,
  title,
  aside,
  children,
}: {
  path: string;
  title: string;
  aside: ReactNode;
  children: ReactNode;
}) {
  return (
    <main className="page-shell">
      <title>{title + " | IIITGSolve"}</title>
      <p className="page-kicker">{path}</p>
      <h1 className="page-title">{title}</h1>
      <div className="page-grid">
        <div className="page-primary">{children}</div>
        <aside className="page-aside">{aside}</aside>
      </div>
      <footer className="dashboard-footer">
        <span>IIIT Guwahati / IST</span>
      </footer>
    </main>
  );
}
