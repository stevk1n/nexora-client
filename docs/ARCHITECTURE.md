# Architecture — proposed, to validate before implementation
Initial game target 26.1.2; Fabric and Java 25 baseline, version-specific Fabric Loom/Loader/API and official mappings must be verified. Do not blindly use 1.21 tutorials. Proposed launcher Tauri + React + TypeScript, Rust backend. Evaluate Windows-first dev testing (founder's actual OS unknown) and cross-platform distribution later. JSON versioned configuration initially; consider SQLite only with rationale. Private GitHub repo proposed, not created. No backend required for initial local launcher/client. Social/cosmetics/cloud later.

## Proposed monorepo boundaries
```
launcher/               # desktop UI and native service boundary
client/                 # Fabric mod, client entrypoint and Minecraft bridges
module-api/             # module metadata/lifecycle/config contracts if justified
modules/                # HUD, visuals, utility, analytics
studio/                 # recorder/replay/domain logic; optional pathfinding adapter
shared/                 # versioned manifests/config schemas, not shared runtime
assets/                 # approved concepts / later production assets
tests/                 # cross-component fixtures and smoke checks (no game binaries)
docs/                   # specs, decisions and evidence
```
Directory layout is indicative; avoid overengineering separate packages before needed. Module system: stable IDs, category, enabled state, dependencies, lifecycle hooks, settings schema, keybinds, HUD widget registry. Fabric entrypoint must remain small. Keep launcher services (auth, profile storage, installer, process, mod discovery, diagnostics) separate from view components. Studio pure logic independent of game bridge, optional adapter capability detected at runtime. Launcher writes versioned configuration/manifest consumed by client; no unauthenticated local server. Migration/atomic writes/backups; local-first.

## Security and legal gates
Verify official Microsoft authentication/application approval and Minecraft entitlement requirements; do not borrow third-party client IDs or store passwords. OS credential vault; no secrets in logs/config/Git. Validate downloads with official hashes and safe paths, bound archives, no remote arbitrary command execution; dependency audit, licence inventory and notices; signed releases and updater with rollback later. Third-party JARs run code, so metadata checks are not a sandbox. Do not redistribute Minecraft, Lunar code/assets or third-party mods without permission. Check Minecraft EULA and usage guidelines, Modrinth API terms, Fabric and all dependencies (including Baritone LGPL obligations if applicable); choose repository licence with founder. Verify Nexora brand availability. No public claims of affiliation or server approval.

## Initial evidence required
Exact dependency/version matrix with source links, build/runtime availability, minimal Fabric launch proof, launcher toolchain check, authentication feasibility and pathfinding compatibility. If blocked, document fallback that preserves scope; founder approves material architectural changes. See SOURCES.md.

## Foundation implementation

`client/` is an independent Gradle project with one client-side Fabric
entry point. It can be built and boot-checked without the standalone launcher.
`shared/profiles/` defines the versioned exchange contract that a future
launcher and client can consume. `tests/` checks the contract and Codex role
configuration. See [ADR-001](DECISIONS.md#adr-001--foundation-boundaries) and
the [compatibility report](STATUS.md#compatibility-and-blockers).

The proposed launcher has a local profile repository inside the native
boundary. The UI receives validated profile data and calls create, rename and
select operations. The repository is the single writer and commits changes
atomically. Derive instance paths from UUIDs beneath an app-owned directory.
Bound input before parsing, reject duplicate keys, detect file/path conflicts,
and preserve prior data on a failed write. Launcher auth, installation and
process management can use the same boundary as they are implemented.

Studio will start with a versioned movement/hotbar event format and a pure
client-tick scheduler, then add the game bridge. Validate private-world
context and explicit user activation before dispatch and clear owned input on
every stop path. Baritone is an optional later adapter. Fabric's exact-target
source exposes client tick and disconnect hooks. Validate hook phase and input
ownership in a private-world smoke before expanding replay scope. [Client tick
hooks](https://github.com/FabricMC/fabric/blob/26.1.2/fabric-lifecycle-events-v1/src/client/java/net/fabricmc/fabric/api/client/event/lifecycle/v1/ClientTickEvents.java) · [Disconnect hook](https://github.com/FabricMC/fabric/blob/26.1.2/fabric-networking-api-v1/src/client/java/net/fabricmc/fabric/api/client/networking/v1/ClientPlayConnectionEvents.java)
