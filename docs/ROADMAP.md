# Roadmap — proposed, gated milestones
| Version | Goal / exit criteria |
|---|---|
| 0.0.1 | Foundation: version matrix, approved architecture, Git, reproducible build instructions, CI skeleton, real launcher shell and isolated profile persistence, minimal Fabric boot smoke test (can be separate); no mock claimed as production |
| 0.1.0 | Standalone legitimate login/download/launch of 26.1.2 Fabric, logs and actionable failures; verified on dev machine |
| 0.2.0 | Module registry, in-game settings, first HUD widgets and profile integration |
| 0.3.0 | Hub search/install with dependency validation, profile isolation, My Mods local import/toggle/update/rollback |
| 0.4.0 | Expanded built-in modules, HUD editor and theme controls, compatibility/benchmark checks |
| 0.5.0 | Studio record/save/exact replay, emergency stop and restrictions; a demonstrated private-world routine |
| 0.6.0 | Relative replay, timeline, bounded loops; pathfinding compatibility spike and optional adapter |
| 0.7.0–0.9.0 | Adaptive playback, more modules, diagnostics, profile/theme sharing, packaging, updater and beta QA |
| 1.0.0 | Public release only after founder approval, licensing/name/security review, real launch and test gates, core Hub and recording features working |
| Later | Wider version support, cosmetics/social/community API, richer workflow automation |

Modrinth and basic Studio are core for the first public release; this internal milestone ordering is a proposal and may be changed to bring Studio prototyping earlier. No release dates or feature parity promises.

## Foundation backlog

| Priority | Task and owner | Status and acceptance |
| --- | --- | --- |
| 1 | NX-003 · Minecraft Developer and QA · Fabric boot | Hosted Java 25 Loom build passed. JAR metadata and Java 25 bytecode verified. Desktop title screen, exact version, startup marker and clean exit remain to be observed. [Procedure](../client/README.md) |
| 2 | NX-007 · Launcher Developer and QA · Native launcher smoke | macOS-first Tauri window scaffold implemented. The locked frontend build and browser checks passed. Run the macOS native smoke before building views. [Procedure](../launcher/README.md) |
| 3 | NX-008A · Launcher Developer and QA · Profile store | Contract and fixtures verified. After the native smoke, implement atomic local create/rename/select, restart persistence, per-ID directories, concurrent-writer handling and read/write failure recovery. Test malformed or unsupported data, duplicate-key rejection, crash recovery and two-profile isolation. |
| 4 | NX-008B · Launcher Developer, Design and QA · Desktop shell | Pending native profile store. Build approved Home and Profiles views, then run keyboard, restart, error recovery and DPI checks. Defer Play until the launcher can launch. |
| 5 | NX-010 and NX-016 · Release Engineer and QA · Hosted integration | Hosted contracts, Fabric build and Linux/Windows installer tests passed. Obtain a macOS installer matrix result and a native execution smoke. Verify the new Linux package smoke in the next hosted run. [Recovery evidence](STATUS.md#hosted-verification-and-recovery-follow-up) |
| 6 | NX-002 follow-up · Launcher Developer and Security · Live integrations | Research complete. Confirm Microsoft application registration and ownership flow on a founder-approved account path. Run a read-only Modrinth search and exact compatible version check on a permitted network before Hub work. |
| 7 | NX-004 follow-up · Automation Engineer and QA · Studio prototype | Research complete. In a compatible private-world dev environment, record and replay a movement/hotbar sequence with a reload and emergency-stop test. Resolve Baritone native dependency rights and test separate runtime compatibility later. |

Completed Foundation reviews and precise owners are in the
[team assignment log](TEAM.md#foundation-assignments). Founder approval and
independent QA gate completion of the milestone.
