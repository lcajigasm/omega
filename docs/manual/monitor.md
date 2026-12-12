# Menu bar monitor

## macOS (shipped)

The native app (`brew install --cask lcajigasm/tap/omega-app`, or `make gui-app`) shows a
**menu bar extra** with:

- Free disk space (title shows percent; alerts at **15%** and **5%** free)
- Last omega session and any **pending ultra/magic plan** actions
- Shortcuts to **Analyze** and **Quick** maintenance

Run menubar-only (no Dock window) from a dev build:

```bash
swift run -c release OmegaApp --menubar
```

The GUI bridge exposes the same data as the `Monitor` RPC (JSON fields: `free_pct`,
`last_run`, `plan_actions`, `alert`).

## Windows and Linux (planned)

System tray UIs are not in the Wails app yet. Until they are:

- Schedule [`omega quick`](tasks.md) or [`omega analyze`](tasks.md) with
  [`omega schedule`](reference.md).
- Build a tray wrapper against the bridge: start `omega-gui-bridge`, poll `Monitor`, and
  shell out to `omega quick` / `omega analyze` from menu items.
- Disk pressure alerts can reuse the same thresholds (`alert`: `low` / `critical`) in your
  wrapper.

Contributions welcome; keep tray code thin and reuse `internal/cli.MonitorStatus` via the
bridge rather than re-implementing disk math.