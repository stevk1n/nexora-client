# Innovation backlog

These proposals are for founder review. The [roadmap](ROADMAP.md) tracks
implementation priorities.

| Proposal | User benefit | Feasibility and dependencies | Risk and priority |
| --- | --- | --- | --- |
| Keyboard workflows for Profiles and Studio events | Users can create and select profiles or inspect saved routines with the keyboard and a screen reader. | Low to medium effort. Use semantic controls, visible focus and status announcements. Verify on the target OS and webview. | Webview accessibility varies. High priority for Profiles once the desktop stack is approved, then Studio. [W3C keyboard guidance](https://github.com/w3c/wcag/blob/main/guidelines/sc/20/keyboard.html) |
| Profile recovery snapshots | Users can preview a previous mod configuration and restore it into a new isolated profile after an update fails. | Medium effort. Depends on atomic profile storage, versioned manifests and install rollback. Store manifest provenance independently of game saves, credentials and JARs. | Older artifacts may disappear. Show unavailable versions and require explicit restore confirmation. High successor priority after Hub install. [Prism instance copies](https://github.com/PrismLauncher/prismlauncher.org/blob/155a797a917830e1ff14b88d25303a427a4ced83/src/content/docs/wiki/help-pages/Instance-copy.md) |
| Studio preflight preview | Users can inspect recorded actions and learn which known starting condition would stop playback. | Medium effort after exact replay and validated imports. Use a read-only event list and precondition checks, with separate action to start playback. | Future world state can change before dispatch. Label unverifiable conditions and retain world/profile permission checks. Medium priority for Studio v0.5–0.6. [ReplayMod path preview](https://github.com/ReplayMod/ReplayMod/blob/13ca34329be20fd3f3d2b2ccb4512c7d3f028871/docs/content.md#path-preview-preview) |
