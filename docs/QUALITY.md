# Quality and release engineering
## Test strategy
- Unit: pure module/config logic, profile persistence/migration, installer path sanitisation/hash validation, dependency resolution including cycles, recording schema and replay state machine, stop/loop limits.
- Integration: mocked API then live Modrinth read smoke, local staged install/rollback, account flow with test mocks and legitimate owner manual login, process lifecycle, Fabric loader boot.
- UI: Home/Hub/My Mods navigation, loading/error/empty states, keyboard/DPI/contrast, profile selection, no misleading badges or fake actions; capture real screenshots when environment supports it.
- Game: real 26.1.2 Fabric launch, module toggles, widget movement, profile isolation, mod conflicts, single-player record/replay, input release on stop, disconnect/world change, forbidden profile activation. Manual test evidence clearly identified.
- Performance: baseline vanilla and Nexora on same hardware/settings/world, FPS and frame-time percentiles, memory, startup, tick/input overhead. No invented benchmarks.
- Security: no token leakage, safe OAuth, hashes, traversal/archives, malicious metadata and routine imports, dependency licence/security audit. Test fail-closed behaviour.

CI should run formatting, lint, unit tests and build with pinned toolchains; add integration/GUI tests where supported. Use fixtures without credentials or Minecraft binaries. Document actual commands and outputs, failures and skipped tests. Each bug ticket records severity, environment, expected and actual behaviour, reproduction, evidence, regression test and owner. Unresolved P0 or P1 security and data-loss defects block release. Independent review after changes, retest fixes, update changelog; founder approves release. Do not publish automatically.

## Defect severity

| Level | Meaning |
| --- | --- |
| P0 | Critical security issue, data loss or complete system failure |
| P1 | Major functionality broken |
| P2 | Significant defect with a workaround |
| P3 | Minor functionality or usability issue |
| P4 | Cosmetic issue or improvement |

See the [bug tracker](BUGS.md) for issue records and retests.

## Desktop and account checks

Once the desktop shell is available, use a temporary application data root.
Use only the keyboard to create two profiles, set one active, rename it, and
close and reopen the window. Verify both profiles and selection persisted,
and check each instance uses a unique directory. Repeat with a write failure
and confirm prior data survives and the draft can be retried. Review at
1280×800, 960×600 and 200% scaling, with reduced motion and the target OS's
screen reader. Start with VoiceOver on macOS. Capture screenshots and record
the driver, OS and result.

Use a developer machine for the [Fabric boot check](../client/README.md).
When the approved Nexora OAuth flow is available, use a legitimate owner
account on that machine. Test browser cancellation, an entitled login,
unavailable entitlement/Profile, successful 26.1.2 launch and sign-out.
Confirm credentials stay in the OS vault, logs are redacted and failed or
cancelled login prevents launch. Attach no tokens or game files to the report.

## Performance baseline

Use the same hardware, driver, Java 25 build, JVM args, resolution, settings,
power mode and copied pregenerated world on vanilla 26.1.2, Fabric Loader
0.20.1 alone, and Fabric plus the identified Nexora JAR. Run a stationary view
and a repeatable minecart route. Warm for 60 seconds, then record 120 seconds
per run across ten interleaved blocks. Control background load and thermals.
Record per-frame timestamps from an OpenGL-compatible tool and verify the
capture is per frame. Retain FPS, p50/p95/p99 frame times and median/peak game
process memory at 1 Hz. Separately measure process launch to rendered title
screen with assets already downloaded.

Publish capture tool versions, raw samples, hardware, settings, JAR hashes,
and paired differences with 95% intervals and a repeated-vanilla noise floor.
Treat differences as detectable when their intervals exclude zero and clear
that measured noise. Agree a practical regression budget after baselining.
