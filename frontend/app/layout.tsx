import type { Metadata } from "next";
import type { ReactNode } from "react";

export const metadata: Metadata = { title: "IIITGSolve" };

export default function RootLayout({ children }: { children: ReactNode }) {
  return <html lang="en"><body style={{ fontFamily: "system-ui, sans-serif", margin: "4rem 8vw" }}>{children}</body></html>;
}
