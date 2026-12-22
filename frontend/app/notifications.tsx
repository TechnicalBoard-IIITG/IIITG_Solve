"use client";

import { useEffect } from "react";
import { istTime, useReport } from "./use-report";

type Notice = {
  id: string;
  kind: "daily" | "contest" | "upcoming" | "result" | "clarification" | "announcement";
  title: string;
  body: string;
  link: string | null;
  at: string;
};

const timeLabels = {
  daily: "Deadline",
  upcoming: "Starts",
  contest: "Deadline",
  result: "Contest closed",
  clarification: "Question asked",
  announcement: "Published",
};

export default function Notifications({ onCount }: { onCount?: (count: number) => void } = {}) {
  const report = useReport<Notice[]>("notifications", 30000);
  const items = report?.data ?? [];
  useEffect(() => {
    if (report?.data && onCount) onCount(report.data.length);
  }, [report?.data, onCount]);
  const status = report?.error ?? (report ? "No new announcements." : "Loading reminders…");
  return (
    <section style={{ overflowWrap: "anywhere" }}>
      <h2>Reminders and announcements</h2>
      {!items.length && <><p>{status}</p>{report && !report.error && <p>Contest reminders will appear here.</p>}</>}
      {items.length > 0 && (
        <ul>
          {items.map((n) => (
            <li key={n.kind + n.id}>
              <strong>{n.link ? <a href={n.link}>{n.title}</a> : n.title}</strong>
              <p>{n.body}</p>
              <small>
                {timeLabels[n.kind]} · <time dateTime={n.at}>{istTime(n.at)}</time>
              </small>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
