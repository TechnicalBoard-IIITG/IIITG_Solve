"use client";

import { useEffect, useState } from "react";

export function useReport<T>(path: string, refreshMs = 0) {
  const [result, setResult] = useState<{ path: string; data?: T; error?: string }>();
  useEffect(() => {
    if (!path) return;
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout>;
    async function load() {
      try {
        const response = await fetch("/api/v1/" + path, { cache: "no-store", signal: controller.signal });
        if (!response.ok)
          throw Error(
            response.status === 401
              ? "Sign in to continue."
              : response.status === 403
                ? "Coordinator access is required."
                : response.status === 404
                  ? "This item is unavailable."
                  : "Unable to load this page.",
          );
        const data: T = await response.json();
        if (!controller.signal.aborted) setResult({ path, data });
      } catch (e) {
        if (!controller.signal.aborted)
          setResult({ path, error: e instanceof Error ? e.message : "Request failed." });
      }
      if (refreshMs && !controller.signal.aborted) timer = setTimeout(load, refreshMs);
    }
    void load();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [path, refreshMs]);
  return result?.path === path ? result : undefined;
}

export function istTime(date: string) {
  return new Date(date).toLocaleString("en-IN", { timeZone: "Asia/Kolkata" }) + " IST";
}

// Static pages can be built in an earlier month than the student's visit.
export function useMonth() {
  const [month, setMonth] = useState("");
  useEffect(() => {
    setMonth(currentMonth());
  }, []);
  return [month, setMonth] as const;
}

function currentMonth() {
  const parts = new Intl.DateTimeFormat("en", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
  }).formatToParts(new Date());
  return parts.find((p) => p.type === "year")!.value + "-" + parts.find((p) => p.type === "month")!.value;
}
