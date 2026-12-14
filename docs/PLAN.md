# Student UI implementation plan

Design reference: [IIITGSolve UI.fig](IIITGSolve%20UI.fig), especially **Master reference · Light & Dark**. Use existing dependencies, routes, API data and permission checks.

Complete and review the student, workspace and staff screen designs in OpenPencil before starting implementation. Use the terminal-inspired light and dark palettes in the master reference. Algorithm workspaces use a split statement/editor layout, testcase and verdict panels, and private submission history. Keep that workspace work scoped separately from the two implementation phases below.

## Phase 1 — Home and sign-in

1. [ ] Build the responsive sign-in and dashboard with the three-bar wordmark, compact navigation, daily challenge states, reminders and role-gated staff links. Keep the existing email-code, sign-out and replay recovery flows. Add a keyboard-operable theme switch that defaults to dark and remembers an explicit choice across reloads.
   - Verify signed-out and signed-in states, daily challenge availability, student and staff navigation, and theme persistence in a browser. Check desktop and 390 px layouts for overflow and keyboard-operable controls.

## Phase 2 — Competition pages

1. [ ] Apply the shared shell and both themes to Contests, Standings, Archive and Profile. Keep forms, tables, permissions, loading and empty states functional. Keep the current route visible in navigation.
   - Verify all four routes in a browser at desktop and 390 px. Check cross-route theme persistence, readable tables and existing route actions.

Run the production frontend build, existing replay-buffer tests and the relevant browser checks before checking off each phase. Start with Phase 1. Approval covers implementation and local verification; release approval is separate.
