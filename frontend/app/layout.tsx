import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";
import ThemeToggle from "./theme-toggle";
import AccountLabel, { DivisionLabel } from "./account-label";
import SiteNavigation from "./site-navigation";

export const metadata: Metadata = { title: "IIITGSolve" };

export default function RootLayout({ children }: { children: ReactNode }) {
  return <html lang="en"><body>
    <script dangerouslySetInnerHTML={{ __html: `try{const t=localStorage.getItem("iiitgsolve:theme");if(t==="light"||t==="dark")document.documentElement.dataset.theme=t}catch{}` }} />
    <header className="site-header">
      <div className="site-header-top">
        <a className="site-brand" href="/" aria-label="IIITGSolve home"><span className="brand-mark" aria-hidden="true"><i/><i/><i/></span><span>IIITGSolve</span></a>
        <span className="site-path">~ / student</span><span className="header-spacer" />
        <ThemeToggle /><span className="header-divider" aria-hidden="true" /><AccountLabel />
      </div>
      <div className="site-nav-row"><SiteNavigation/><DivisionLabel /></div>
    </header>
    {children}
  </body></html>;
}
