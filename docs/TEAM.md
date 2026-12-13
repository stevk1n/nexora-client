# AI engineering team
The primary Codex chat is project lead; founder owns product decisions. Ten specialist role configs are in `.codex/agents/`. They are invoked as needed, not autonomous persistent staff. Project configuration proposes a four-agent concurrency cap; model/permissions inherit from parent. If current Codex cannot load them, delegate with the same role instructions manually.

| Role | Responsibility |
|---|---|
| architect | Architecture, compatibility, boundaries and ADRs |
| launcher_dev | Desktop UI/native launcher services and Modrinth |
| minecraft_dev | Fabric game bridge and built-in modules |
| automation_dev | Recorder, state machine, replay and optional pathfinding |
| design | Brand, UX, accessibility, component specs |
| qa | Independent bug reproduction, regression tests, verification |
| security | Authentication, downloads, secrets, licences and threat review |
| performance | Benchmarking and measurable optimisation |
| innovation | New feature ideas and competitor research, proposals only |
| release | CI, packaging, changelog and release gates |

Each assignment includes task ID, exact scope, allowed paths, acceptance criteria, test commands and dependencies. Agent report: summary, files touched, test commands/results, risks/blockers, follow-up. Read-only research and review in parallel; implementation only in disjoint paths or separate worktrees. No simultaneous edits to shared manifests; lead owns integration. Review agent must not simply rubber-stamp developer. QA reports evidence and severity; developer fixes; QA retests. Security blocks release on unresolved serious risks. Founder decides product scope and releases. Agents cannot guarantee no bugs or run continuously just from configs.

## Routine review prompt
Review the current branch against main. Spawn qa, security and architect for independent read-only findings; have performance review any hot-path changes and innovation suggest at most three product improvements separately. Wait for all reports. Consolidate actionable findings with file/line, reproduction, severity, proposed fix and test. Do not edit or merge during review unless authorised. After fixes, rerun tests and record evidence in docs/STATUS.md.

Future optional Codex scheduled tasks: periodic test run/bug triage, dependency and security review, weekly feature proposals. Set them up only with founder approval and a suitable execution environment; none are configured by this kit.

## Foundation assignments

All ten specialist investigations and reviews ran as independent, read-only
Cloud workers. The project lead integrated changes in the checked-out tree.
Each worker inherited the role brief directly from the lead. The TOMLs remain
available for new trusted local projects. The initial batch used four
specialists. Local Codex backends can count the root toward their configured
thread limit.

| ID | Owner | Scope and dependency | Acceptance evidence and state |
| --- | --- | --- | --- |
| NX-001 | Architect | Official 26.1.2 sources and proposed component boundaries | Version matrix and licence sources corroborated. Research complete. |
| NX-002 | Launcher Developer | Launcher stack, Microsoft prerequisites and Modrinth source | Official guides and live access probed. Research complete, desktop/account/live tests pending. |
| NX-003 | Minecraft Developer | Fabric client and Java/Gradle checks after scaffold | Wrapper and source-level smoke passed. Full build and graphical smoke blocked. |
| NX-004 | Automation Engineer | Baritone tagged release, recording model and scope guards | Release JAR hash and exact target verified. Research complete, integrated runtime and native dependency rights pending. |
| NX-005 | Design | Approved concept assets and first desktop interaction slice | Visual review, contrast calculations and interaction acceptance supplied. Complete. |
| NX-006 | Security | Bootstrap, profile schema, future account and dependency risks | Official checksums and source licences matched, negative schema cases passed. Current review complete. |
| NX-007 | Project Lead | Handover, local checkout, architecture and specification reconciliation | Working tree and ADR integrated. Desktop decisions pending. |
| NX-008 | Project Lead | Shared profile contract, Fabric entry point, CI and docs | Groundwork implemented and reviewed. Follow-up sub-tasks in the [roadmap](ROADMAP.md#foundation-backlog). |
| NX-009 | QA | Independent review after NX-008 | 7/7 contract/agent tests passed and NX-BUG-001 independently reproduced and retested. Complete. |
| NX-010 | Release Engineer | Workflow, pins and repeatable tests after NX-008 | Actionlint passed, official action and wrapper pins matched, clean venv passed. Local review complete, hosted CI pending. |
| NX-011 | Innovation | Compare official Prism and ReplayMod documentation | Three founder-review proposals recorded. Complete. |
| NX-012 | Performance Engineer | Review executable entry point and plan matched desktop runs | Startup-only source path reviewed and reproducible baseline procedure recorded. Complete, measurements pending game build and boot. |

| ID | Owner | Scope and dependency | Acceptance evidence and state |
| --- | --- | --- | --- |
| NX-013 | Release Engineer | Exact 26.1.2 development JAR for the requested installer | Reproducible Java 25 build against official Loader source, SHA-256 and startup marker verified. |
| NX-014 | QA | Installation, in-place update and isolation after installer implementation | Independent tests and Linux package smoke. Native Windows/macOS verification remains pending. |
| NX-015 | Security | Filesystem and update integrity review | Receipt ownership, confined file operations and staging corrections reviewed. Development packages are unsigned. |

## Recovery assignments

The lead resumed coordination against GitHub `main` and loaded all ten role
files. Independent Cloud specialists received the corresponding checked-in
briefs. The launcher and release specialists have disjoint implementation
paths. QA, Security, Performance and Innovation reviewed independently.

| ID | Role | Result |
| --- | --- | --- |
| NX-007 | Launcher Developer, QA and Security | Added the approved macOS-first Tauri window scaffold in an isolated worktree. QA rebuilt and rendered the frontend independently. Security reviewed the dependency locks, loopback development URL and production CSP. The native macOS smoke is pending. |
| NX-016 | Release, QA and Security | Recovered exact-commit CI evidence and the macOS runner cancellation annotation. Added and independently tested the Linux artifact smoke with temporary profile isolation. |
| NX-017 | Performance | Reviewed the startup-only entry point and confirmed the packaging check has no game execution path. Matched desktop measurements await the first real boot. |
| NX-018 | Innovation | Rechecked W3C keyboard, Prism instance-copy and ReplayMod preview references. Existing priorities stand. Verify Foundation keyboard workflows with VoiceOver on macOS. |
