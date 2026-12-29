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
          setResult({ path, error: errorText(e, "Request failed.") });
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

// Browsers report a dropped connection as a TypeError with an unhelpful message.
export function errorText(error: unknown, fallback = "Request failed.") {
  if (error instanceof TypeError) return "Connection lost. Check your network and try again.";
  return error instanceof Error ? error.message : fallback;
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

export function previousMonth(month: string) {
  const [year, number] = month.split("-").map(Number);
  return new Date(Date.UTC(year, number - 2, 1)).toISOString().slice(0, 7);
}

export function currentMonth() {
  const parts = new Intl.DateTimeFormat("en", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
  }).formatToParts(new Date());
  return parts.find((p) => p.type === "year")!.value + "-" + parts.find((p) => p.type === "month")!.value;
}
