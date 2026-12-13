# Nexora v0.0.1 Foundation

**13 December 2026 · In progress**

Recovery started from a clean checkout at GitHub `main` commit
`c6a5eb943cba752c0524f43fa0a953782dbcd9d5`, the only commit at recovery.
The uploaded ZIP is the earlier planning handover. Its checksums passed and
the approved concept boards and ten specialist briefs match the repository
byte for byte. The kickoff prompt and initial status in the ZIP record the
original planning session. The GitHub checkout supplied the later implementation
and agent handoffs. No open GitHub issues were returned during recovery.

Foundation includes the Fabric boot-check project, the shared profile exchange
contract, the standalone offline installer and GitHub Actions coverage.
Minecraft Java 26.1.2, the standalone launcher, compatible Fabric mods,
Modrinth, deep customisation and recording/replay remain the approved scope.
The founder has now approved a macOS-first launcher using Tauri v2, React,
TypeScript and Rust. Native profile persistence and graphical Minecraft boot
are pending. [Source commit](https://github.com/stevk1n/nexora-client/commit/c6a5eb943cba752c0524f43fa0a953782dbcd9d5)

## Hosted verification and recovery follow-up

| Check | Result |
| --- | --- |
| Foundation GitHub Actions | Run `49130384779` completed with overall failure. Contracts, Linux and Windows installer tests, and the Java 25 Loom build and packaging passed. GitHub cancelled the macOS job before any steps ran because it could not assign a hosted macOS arm64 runner. The existing macOS matrix remains the verification path. [Actions run](https://github.com/stevk1n/nexora-client/actions/runs/49130384779) |
| Hosted installer artifacts | Artifact `16682349072` matched GitHub's SHA-256. QA inspected all six ZIPs and ran the Linux amd64 executable against an isolated profile. Version reporting, install, idempotent reinstall, receipt digest and profile isolation passed. The installed Loom JAR has SHA-256 `624b27a7f01d017994bdd0ae50c00e3b90e8ac0651e8aa469c82bfa833d497f2`. Native execution of the Windows and macOS ZIPs remains unverified. [Artifacts](https://github.com/stevk1n/nexora-client/actions/runs/49130384779#artifacts) |
| NX-016 · Automated package smoke | `installer/smoke-linux.sh` now gates workflow artifact upload on running the extracted Linux installer and comparing the installed JAR with the original build output. The smoke also checks executable permissions, repeat installation, receipt integrity and profile isolation. Independent QA passed on the original package and a fresh build from the recovered Loom JAR. It rejected a different JAR with the same version. The new workflow step awaits a hosted run. [Local procedure](../installer/README.md) |
| NX-007 · Native launcher scaffold | Added a minimal Tauri window with locked Rust and npm dependencies and a React/TypeScript frontend. Independent `npm ci`, `npm run build` and Chromium rendering with the production policy passed, including size and overflow checks. Cargo resolved the lock and began compiling on Cloud Linux, then stopped at the missing GLib development dependency. The native macOS build and window launch await a Mac. [Native procedure](../launcher/README.md) |
| Agent configuration and local tests | All ten TOML profiles and the four-thread configuration passed the seven Python tests. The trusted-project Codex strict startup check passed. Cloud workers received their corresponding checked-in briefs directly. Named discovery through the app-server UI remains unverified. Go 1.26.12 `go test -race -v ./...` (six tests), `go vet ./...`, Bash syntax validation and actionlint 1.7.12 passed. |
| Game and performance | The successful hosted Loom build clears the build gate. The graphical game boot remains pending. Fabric Maven still returned HTTP 403 from the managed environment. The startup-only client entry point has no tick or render hooks. Actual startup, frame-time and memory measurements await a real desktop boot and matched runs. [Performance procedure](QUALITY.md#performance-baseline) |

## Earlier Foundation development report

| Deliverable | Evidence and state |
| --- | --- |
| Repository | Read all handover specs, both concept boards and all ten specialist TOMLs. The Cloud checkout was empty on branch `work` with an existing `origin` and no commits. The handover described the ZIP's state; it did not describe the configured checkout. |
| Agent team | The lead assigned all ten specialist roles as independent Cloud workers, starting with a batch of four. See [assignments and handoffs](TEAM.md). TOML checks passed and Codex strict startup validation accepted the project with a per-command trust override. Managed Cloud workers received their role briefs directly. Named project-role discovery through the local app server remains unverified because its state directory is read-only. |
| Profile contract | `shared/profiles/` specifies UUIDv4 identity, display name, exact game target and profile kind. Two fixtures exercise independent profiles; QA also checked invalid and cross-engine cases. Filesystem persistence and isolation remain acceptance tests for the launcher slice. |
| Fabric client | `client/` has a client-only entry point, exact version metadata and a checksum-pinned Gradle wrapper. Compiled the entry point against official Loader 0.20.1 interface source on Java 25. A standalone JVM invocation emitted the expected marker once. |
| CI and tests | `.github/workflows/foundation.yml` adds separate contract and Fabric build jobs with read-only permissions and SHA-pinned actions. `tests/` holds seven passing tests and hash-locked test dependencies. Workflow passed actionlint v1.7.12. Hosted jobs have not run. |
| Defects | QA reproduced Unicode validation drift in profile names. NX-BUG-001 was fixed and independently retested across Python and Node. See the [bug tracker](BUGS.md). |
| Security | No high-priority defect in the current scaffold. Verified Gradle wrapper provenance and hashes, and upstream Loom MIT and Loader Apache-2.0 licences. The future launcher requires approved OAuth, native vault storage, safe staged installs, dependency verification and release signing. Legal review of Minecraft and Modrinth terms remains open. |
| Performance | No launcher or game performance measurements. The boot check logs once and introduces no tick loop. See the [baseline procedure](QUALITY.md#performance-baseline). |
| Innovation | Independent research produced three proposals for keyboard workflows, profile recovery and Studio preflight. See the [innovation backlog](INNOVATION.md). |

## Compatibility evidence from the initial Foundation session

| Component | Evidence |
| --- | --- |
| Cloud toolchain | Debian 13 x86-64, Git 2.56.1, Node 24.22.3, npm 11.19.1, Python 3.12.14 and Codex CLI 0.172.0-alpha.2. Default Java is 21.0.13. A checksum-verified JDK 25.0.5.1 was used from temporary storage. Rust, Cargo and the native GTK3/WebKitGTK development libraries were unavailable. |
| Minecraft and Fabric | Fabric's [exact-target example](https://github.com/FabricMC/fabric-example-mod/tree/177067b64ae9928e4e1ad67b4ec83250d5d6e7d9) uses 26.1.2, Java 25, Loader 0.20.1 and Gradle 9.8.2. The game is unobfuscated and the plugin ID is `net.fabricmc.fabric-loom`. The example uses a Loom snapshot. Nexora pins the [stable Loom 1.19.7 candidate](https://github.com/FabricMC/fabric-loom/tree/v1.19.7). Fabric API [0.155.4+26.1.2](https://github.com/FabricMC/fabric/blob/0.155.4%2B26.1.2/gradle.properties) is optional for this slice. Fabric Maven and Meta as well as Mojang's game hosts returned proxy CONNECT 403; the direct manifest, full build and graphical boot remain unverified. |
| Desktop stack | The handover proposed Tauri v2 with React, TypeScript and Rust. Node was available for frontend work. [Tauri v2 prerequisites](https://github.com/tauri-apps/tauri-docs/blob/v2/src/content/docs/start/prerequisites.mdx) |
| Microsoft account | Official guidance supports public-client registration for personal Microsoft accounts and system-browser authorisation code flow with PKCE S256 and state. Store credentials in the native vault and keep them out of the renderer. Review the Minecraft app approval route and verify Xbox trust exchange, Minecraft entitlement and Java profile as distinct checks before enabling Play. No account or borrowed application ID was used. [Microsoft app registration](https://github.com/MicrosoftDocs/entra-docs/blob/abc5c8960ade5b5e9957b6a23bc76806077bef71/docs/identity-platform/quickstart-register-app.md) · [OAuth flow](https://github.com/MicrosoftDocs/entra-docs/blob/abc5c8960ade5b5e9957b6a23bc76806077bef71/docs/identity-platform/v2-oauth2-auth-code-flow.md) · [Minecraft app review](https://aka.ms/mce-reviewappid) · [Prism implementation reference](https://github.com/PrismLauncher/PrismLauncher/blob/2dc9d80eb8054303bc6b96161897448997ab1511/launcher/minecraft/auth/AuthFlow.cpp) |
| Modrinth | The supported v2 API provides anonymous search and project versions. Send an identifying User-Agent, honour rate-limit headers, apply Fabric and 26.1.2 filters, and recheck loader, game version, client environment and dependencies on the chosen version. Stage and verify size/hash before atomic installation. Live API and terms access returned CONNECT 403. [Modrinth v2 source](https://github.com/modrinth/code/blob/a15467a5c4f2de4385d2a53f28928beb0f805cec/apps/labrinth/src/api_v2_description.md) · [Project version route](https://github.com/modrinth/code/blob/a15467a5c4f2de4385d2a53f28928beb0f805cec/apps/labrinth/src/routes/v2/versions.rs) |
| Baritone | Upstream v1.18.0 explicitly targets Minecraft 26.1.2 and Java 25. The published Fabric API JAR matched GitHub's SHA-256 and declares Minecraft `26.1.*` plus Loader `>=0.19.3`. Nexora runtime compatibility remains untested. Baritone declares LGPL 3.0 and embeds native `nether-pathfinder` 1.6, whose redistribution rights remain unverified. Keep this optional and outside Foundation. [Baritone release and tagged build](https://github.com/cabaletta/baritone/releases/tag/v1.18.0) · [Tagged build properties](https://github.com/cabaletta/baritone/blob/v1.18.0/gradle.properties) · [Native dependency](https://github.com/babbaj/nether-pathfinder/tree/v1.6) |

## Initial local verification record

| Check performed | Outcome |
| --- | --- |
| Fresh Python venv, `python -m pip install --require-hashes -r tests/requirements.txt` and `python -m unittest discover -s tests -v` | 7 passed. Independent release and QA agents repeated the check. |
| Draft 2020-12 and Node ECMAScript checks for blank Unicode names | Agreed after NX-BUG-001 fix. Both accepted accented and Japanese names and a 64-code-point astral label. |
| `codex app-server --print-startup-config --strict-config` with ephemeral per-command project trust | Parsed. All ten role files parsed as TOML, and the concurrency field matches the upstream schema. Interactive app-server role selection remains unverified. |
| `actionlint -no-color .github/workflows/foundation.yml`, shell syntax check and Gradle SHA-256 comparisons | Passed locally. Action SHAs matched upstream tags. CI selects Python 3.12 and Java 25 version families, with intentionally floating patch versions. |
| `JAVA_HOME=<verified JDK 25> ./gradlew --version` | Passed with a verified official distribution seeded into a temporary wrapper cache. Initial wrapper download failed with `UnknownHostException: services.gradle.org` from the JVM. |
| `javac --release 25` against the immutable [Loader interface source](https://github.com/FabricMC/fabric-loader/blob/cb9523bc29ef775c50b6aef5e43bc56927cd8e67/src/main/java/net/fabricmc/api/ClientModInitializer.java), then standalone JVM entry point smoke | Passed. `javap` showed class-file version 69 and the expected interface. One startup marker was observed. |
| `./gradlew --no-daemon --console=plain clean build` with Java 25 and an isolated Gradle home | Blocked during Loom 1.19.7 resolution. No packaged client artifact. |
| Native launcher, real Minecraft boot, Modrinth live search and entitled Microsoft account | Pending. See [client build and smoke](../client/README.md) and the [desktop test plan](QUALITY.md#desktop-and-account-checks). |

## Next gates and founder decisions

1. Run the native launcher window smoke on macOS, then implement Home and
   Profiles with real create, rename, select and restart persistence in
   independent local instances. [Foundation backlog](ROADMAP.md#foundation-backlog)
2. Obtain a macOS installer matrix result and run the packaged executable on
   macOS. Use the hosted Fabric build to perform the graphical Minecraft
   26.1.2 smoke on a suitable development machine.
3. Before account implementation, confirm the registration owner and review
   Minecraft's application approval route. Before public distribution,
   confirm project licensing, branding clearance and applicable policies.

## Earlier installer follow-up · NX-013 to NX-015

The founder requested a simple installation and update path for the current
Fabric build. `installer/` adds standalone offline packages for Windows,
macOS and Linux. A later version comes in a new ZIP. Opening its installer
against the same Fabric game directory updates the existing Nexora JAR.
The installer checks version, target, mod identity and a local digest receipt
before overwriting the managed file. It stages replacements and preserves
other profile files.

The development payload is the exact Foundation client class and Fabric
metadata compiled with verified JDK 25 against the upstream Loader 0.20.1
interface at commit `cb9523bc29ef775c50b6aef5e43bc56927cd8e67`. The JAR
includes Nexora code and metadata. Its SHA-256 is
`f43d9a20a744f9317c71f773b3ccbdc33e8f5462e1027d599eeddca0888862a2`.
The release specialist reproduced the JAR and ran its startup marker in a
standalone JVM. Loom resolution was blocked during that session.

The installer uses Go 1.26.12 standard library and Python 3.12 packaging.
It builds separately from the desktop launcher. See the
[installation and packaging guide](../installer/README.md). Hosted CI will
build from the normal Loom output. The offline builds require an existing
Minecraft and Fabric installation. A published signed update feed remains
outside this development delivery.

Verification passed for `go test -race -v ./...` (six installer tests),
`go vet ./...`, the seven Foundation Python checks, and actionlint. Independent
Linux QA installed the bundled JAR byte-for-byte in a temporary game directory,
updated it using a 0.0.2 test fixture, refused an older installer and confirmed
world, mod and second-profile isolation. The test fixture was kept outside
the distributable packages. Windows and macOS executables were cross-built;
native execution and the Minecraft boot remain unverified.
