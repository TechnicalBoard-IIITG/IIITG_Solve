"use client";

import { usePathname } from "next/navigation";
import { useEffect, useRef } from "react";

const studentLinks = [["/", "Overview"], ["/contests", "Contests"], ["/standings", "Standings"], ["/archive", "Archive"], ["/profile", "Profile"], ["/integrity", "Integrity"]];
const staffLinks = [["/daily-schedule", "Schedule"], ["/problems", "Problem bank"], ["/event-operations", "Events"], ["/operations-health", "Health"], ["/replay-review", "Replay"], ["/championship", "Championship"]];

export function useStaffPage() {
  const pathname = usePathname();
  return staffLinks.some(([href]) => href === pathname);
}

export function SitePath() {
  const home = usePathname() === "/";
  const staff = useStaffPage();
  return <span className="site-path">~ / {home ? "overview" : staff ? "staff" : "student"}</span>;
}

export default function SiteNavigation() {
  const pathname = usePathname();
  const staff = useStaffPage();
  const nav = useRef<HTMLElement>(null);
  // On narrow screens the row scrolls, so bring the current page into view.
  useEffect(() => {
    const row = nav.current, link = row?.querySelector<HTMLElement>("[aria-current]");
    if (row && link) row.scrollLeft = link.offsetLeft - row.offsetLeft;
  }, [pathname]);
  return <nav ref={nav} className="site-nav" aria-label={staff ? "Staff navigation" : "Student navigation"}>{(staff ? staffLinks : studentLinks).map(([href, label]) => <a href={href} key={href} aria-current={href === pathname ? "page" : undefined}>{label}</a>)}</nav>;
}
