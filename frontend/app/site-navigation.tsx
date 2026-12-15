"use client";

import { useEffect, useRef } from "react";

const links = [["/", "Overview"], ["/contests", "Contests"], ["/standings", "Standings"], ["/archive", "Archive"], ["/profile", "Profile"], ["/integrity", "Integrity"]];

export default function SiteNavigation() {
  const nav = useRef<HTMLElement>(null);
  useEffect(() => {
    nav.current?.querySelectorAll("a").forEach(link => {
      if (new URL(link.href).pathname === window.location.pathname) link.setAttribute("aria-current", "page");
    });
  }, []);
  return <nav ref={nav} className="site-nav" aria-label="Student navigation">{links.map(([href, label]) => <a href={href} key={href}>{label}</a>)}</nav>;
}
