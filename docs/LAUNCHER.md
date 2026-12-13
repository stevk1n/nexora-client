# Launcher and Hub
Approved concept: `assets/concepts/launcher-concept.png`. Treat text, mod versions, compatibility badges, download counts and news in image as illustrative only.

## Navigation
Home (play, version/profile, account, activity, news); Play (installations); Hub (Modrinth); My Mods (installed third-party mods); Profiles; Servers; Studio (routine library); Themes; Settings. Later Cosmetics and Pulse may be separate screens. Download manager, crash centre, compatibility centre, safe mode, backups and live console accessible from relevant views. Real actions or explicit unavailable state only.

## Hub — core release scope
Search, pagination, categories, relevance/popularity/recent sorting, compatible-only default Minecraft 26.1.2 + Fabric, details with author, screenshots, version and changelog, install to explicit active profile. Fetch version records before choosing an artifact; check loader, game version and client suitability. Resolve required dependencies recursively with deduplication, cycles/conflicts detection, version constraints and a user-reviewed install plan. Optional deps only with consent. Verify file hash from trusted metadata, size and safe filename; download into staging, atomic install, rollback on failure. Keep a versioned manifest/lock per profile including project/version ID, filename, hash, source, enabled state. Respect API limits, User-Agent and retry/backoff; cache, cancel, expose clear offline/errors. Never silently execute downloads or claim all third-party mods are safe.

## My Mods
Add local JAR via drag/drop or picker, inspect metadata without running it, warn about untrusted code; detect duplicates, dependencies, known incompatibilities; enable/disable via isolated profile files while game stopped; remove, update one/all with confirmation and rollback, history, open mods folder, export manifest, backup config. Distinguish bundled Nexora modules from external mods. Compatibility status means validated metadata/known constraints, not guaranteed runtime success. Safe mode disables third-party mods without destroying them.

## Profiles
Separate game directories, mods, config, HUD, keybinds, resource packs/shaders and RAM settings. Suggested PvP, Survival, Automation, Content Creation, Vanilla+ and Custom. Explicitly select launch target; no accidental automation in competitive instance. Server favourites and profile association later; no automatic automation consent based on server name.

## Launch and security
Use legitimate Microsoft OAuth and entitlement check; verify application registration requirements and account flows. No password collection or ownership bypass. System-browser sign-in as appropriate, secure OS credential storage, redact secrets, sign-out clears local session. Download official Minecraft and required libraries/assets, verify hashes, compatible Java runtime, Fabric metadata, platform natives, classpath and process arguments. No Minecraft binaries in Git or Nexora installer. Pass arguments safely (no shell interpolation). Show process state, logs, cancellation and actionable errors. Validate directory paths and handle incomplete downloads. Test real game launch on founder's machine before marking done.

## MVP acceptance
Real search filters, empty/error/loading states; install a verified compatible mod and required dependencies into profile A, profile B unchanged; local JAR add, disable and rollback; crash recovery; legitimate login and a clean game launch. First vertical slice may be narrower (see roadmap).
