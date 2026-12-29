import type { ReactNode } from "react";
import "./globals.css";
import { appearanceScript } from "./appearance";
import ThemeToggle from "./theme-toggle";
import AccountLabel, { DivisionLabel } from "./account-label";
import SiteNavigation, { SitePath } from "./site-navigation";

export default function RootLayout({ children }: { children: ReactNode }) {
  return <html lang="en" suppressHydrationWarning>
    <head><script dangerouslySetInnerHTML={{ __html: appearanceScript }} /></head>
    <body>
    <header className="site-header">
      <div className="site-header-top">
        <a className="site-brand" href="/" aria-label="IIITGSolve home"><span className="brand-mark" aria-hidden="true"><i/><i/><i/></span><span>IIITGSolve</span></a>
        <SitePath /><span className="header-spacer" />
        <ThemeToggle /><span className="header-divider" aria-hidden="true" /><AccountLabel />
      </div>
      <div className="site-nav-row"><SiteNavigation/><DivisionLabel /></div>
    </header>
    {children}
  </body></html>;
}
