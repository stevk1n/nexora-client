# Decision log — 2026-12-13
| Item | Status |
|---|---|
| Nexora Client name | Founder selected working name; availability unverified |
| Logo concept | Founder approved geometric N, cyan-blue gradient, orbital ring |
| Launcher concept | Founder approved Home/Hub/My Mods board |
| Minecraft version | Founder confirmed 26.1.2 initially |
| Product | Independent Lunar-style client, standalone launcher, more customisation/features, custom mods |
| Modrinth | Founder specifically requested in-launcher search and installation |
| Automation | Founder requested recording/copying actions demonstrated by player; flagship |
| Professional project | Founder confirmed; wants coordinated AI team for development, bug testing and ideas |
| Codex | Founder wants to move implementation there; this kit is the handoff |
| Fabric, Java 25 | Planned baseline; exact toolchain pin and game test pending |
| Tauri/React/TypeScript/Rust | Proposed, validate and approve |
| Baritone/adaptive playback | Proposed follow-on; exact version compatibility/licence pending |
| Tagline, palette/fonts, feature names | Working design from approved concept, subject to production refinement |
| Roadmap and agent concurrency | Handover proposals, not founder-approved implementation decisions |
| Competitive and automation separation | Proposed mandatory product safeguard, server rules apply |
| GitHub private repo | Proposed, not created; founder approves remote/account |
| OS/platform priorities, code licence, monetisation, app registration, public branding | Unresolved |

Future changes: append dated decision, status, rationale, alternatives and founder approval reference. Do not silently turn proposals into confirmed requirements.

## ADR-001 — Foundation boundaries

**13 December 2026 · In effect for the Foundation groundwork**

The founder's kickoff authorises initial Foundation implementation. Keep the
exact-target Fabric build in `client/` and define the launcher/client profile
exchange in `shared/profiles/`. The JDK and game boot check can progress
independently of desktop packaging and account approval. JSON Schema gives
both prospective consumers a common contract and avoids committing to a
desktop stack or storage engine.

Use an immutable UUIDv4 for instance identity and a separate editable name.
The versioned schema rejects arbitrary paths and permissions. The future
native store still owns duplicate-key handling, atomic persistence, concurrent
writes and filesystem isolation. Build the Fabric smoke with Loader alone
until a Fabric API consumer exists.

A combined launcher/game build would couple separate development toolchains.
Separate service packages for authentication or playback can wait for their
first real consumers. Tauri and the proposal for Windows-first testing remain
founder decisions. Baritone remains optional pending runtime and dependency
licence review after its exact-version source check. GitHub Actions workflow
source is in the configured checkout; any remote changes remain subject to
founder approval.
