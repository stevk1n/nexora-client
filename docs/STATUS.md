# Nexora v0.0.1 Foundation

**13 December 2026 · In progress**

The handover was imported into the configured Cloud checkout. The Foundation
now has a Fabric boot-check project, a tested profile exchange contract and a
two-job CI workflow. The desktop launcher, native profile persistence and
graphical game boot are still pending. The approved Minecraft target, concepts
and record-by-demonstration product requirements are in force.

## Development report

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

## Compatibility and blockers

| Component | Evidence |
| --- | --- |
| Cloud toolchain | Debian 13 x86-64, Git 2.56.1, Node 24.22.3, npm 11.19.1, Python 3.12.14 and Codex CLI 0.172.0-alpha.2. Default Java is 21.0.13. A checksum-verified JDK 25.0.5.1 was used from temporary storage. Rust, Cargo and the native GTK3/WebKitGTK development libraries were unavailable. |
| Minecraft and Fabric | Fabric's [exact-target example](https://github.com/FabricMC/fabric-example-mod/tree/177067b64ae9928e4e1ad67b4ec83250d5d6e7d9) uses 26.1.2, Java 25, Loader 0.20.1 and Gradle 9.8.2. The game is unobfuscated and the plugin ID is `net.fabricmc.fabric-loom`. The example uses a Loom snapshot. Nexora pins the [stable Loom 1.19.7 candidate](https://github.com/FabricMC/fabric-loom/tree/v1.19.7). Fabric API [0.155.4+26.1.2](https://github.com/FabricMC/fabric/blob/0.155.4%2B26.1.2/gradle.properties) is optional for this slice. Fabric Maven and Meta as well as Mojang's game hosts returned proxy CONNECT 403; the direct manifest, full build and graphical boot remain unverified. |
| Desktop stack | Node is usable for frontend work. Tauri v2 with React, TypeScript and Rust remains the proposed stack. Native Tauri must be built and exercised on the chosen OS. [Tauri v2 prerequisites](https://github.com/tauri-apps/tauri-docs/blob/v2/src/content/docs/start/prerequisites.mdx) |
| Microsoft account | Official guidance supports public-client registration for personal Microsoft accounts and system-browser authorisation code flow with PKCE S256 and state. Store credentials in the native vault and keep them out of the renderer. Review the Minecraft app approval route and verify Xbox trust exchange, Minecraft entitlement and Java profile as distinct checks before enabling Play. No account or borrowed application ID was used. [Microsoft app registration](https://github.com/MicrosoftDocs/entra-docs/blob/abc5c8960ade5b5e9957b6a23bc76806077bef71/docs/identity-platform/quickstart-register-app.md) · [OAuth flow](https://github.com/MicrosoftDocs/entra-docs/blob/abc5c8960ade5b5e9957b6a23bc76806077bef71/docs/identity-platform/v2-oauth2-auth-code-flow.md) · [Minecraft app review](https://aka.ms/mce-reviewappid) · [Prism implementation reference](https://github.com/PrismLauncher/PrismLauncher/blob/2dc9d80eb8054303bc6b96161897448997ab1511/launcher/minecraft/auth/AuthFlow.cpp) |
| Modrinth | The supported v2 API provides anonymous search and project versions. Send an identifying User-Agent, honour rate-limit headers, apply Fabric and 26.1.2 filters, and recheck loader, game version, client environment and dependencies on the chosen version. Stage and verify size/hash before atomic installation. Live API and terms access returned CONNECT 403. [Modrinth v2 source](https://github.com/modrinth/code/blob/a15467a5c4f2de4385d2a53f28928beb0f805cec/apps/labrinth/src/api_v2_description.md) · [Project version route](https://github.com/modrinth/code/blob/a15467a5c4f2de4385d2a53f28928beb0f805cec/apps/labrinth/src/routes/v2/versions.rs) |
| Baritone | Upstream v1.18.0 explicitly targets Minecraft 26.1.2 and Java 25. The published Fabric API JAR matched GitHub's SHA-256 and declares Minecraft `26.1.*` plus Loader `>=0.19.3`. Nexora runtime compatibility remains untested. Baritone declares LGPL 3.0 and embeds native `nether-pathfinder` 1.6, whose redistribution rights remain unverified. Keep this optional and outside Foundation. [Baritone release and tagged build](https://github.com/cabaletta/baritone/releases/tag/v1.18.0) · [Tagged build properties](https://github.com/cabaletta/baritone/blob/v1.18.0/gradle.properties) · [Native dependency](https://github.com/babbaj/nether-pathfinder/tree/v1.6) |

## Verification record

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

1. Confirm the initial desktop OS and approve or revise the proposed
   Tauri/React/TypeScript/Rust stack. The first slice is Home and Profiles with
   real create, rename, select and restart persistence in independent local
   instances. See the [prioritised backlog](ROADMAP.md#foundation-backlog).
2. Resolve official artifact access in an authorised build environment and
   run the clean Fabric build and local graphical smoke at 26.1.2.
3. Before account implementation, confirm the registration owner and review
   Minecraft's application approval route. Before public distribution,
   confirm project licensing, branding clearance and applicable policies.

## Installer follow-up · NX-013 to NX-015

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
standalone JVM. Loom resolution and Minecraft boot remain pending.

The installer uses Go 1.26.12 standard library and Python 3.12 packaging.
It is independent of the proposed desktop launcher stack. See the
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
