# Nexora desktop launcher

The Foundation window checks that the Tauri v2 and React launcher starts
and renders for Minecraft Java 26.1.2 with Fabric. This milestone step uses
a development window and keeps the profile store, Home and Profiles views
for their own acceptance checks. The transparent development icon fulfils
Tauri's compile-time requirement while the production icon is pending.

## macOS smoke

Use a macOS desktop with Xcode Command Line Tools (`xcode-select --install`),
[rustup](https://rustup.rs/) and Node.js 22.12 or later with npm. The project
selects Rust 1.100.1 through `rust-toolchain.toml`. Use the native toolchain
for the host's architecture. See the [Tauri prerequisites](https://v2.tauri.app/start/prerequisites/).

From the repository root:

```sh
cd launcher
npm ci
npm run desktop:dev
```

Confirm a native window titled **Nexora Client** opens and shows
**Foundation for Minecraft Java 26.1.2 with Fabric**. Resize the window,
then quit with Cmd–Q. Record the macOS version and architecture, rendering,
and exit result. The dev server uses `127.0.0.1:1420`.

Build and launch the local standalone binary to check the embedded frontend:

```sh
npm run desktop:build
./src-tauri/target/release/nexora-launcher
```

Repeat the window check after stopping the dev server. This builds an
unbundled development executable for the host and skips installer packaging.

## Checks and dependencies

`npm ci` installs the locked dependencies. `npm run build` type-checks
the TypeScript and writes the static frontend to `dist/`. The native commands
use the Cargo lockfile. The standalone renderer uses a content security
policy for local assets. The Vite development server serves over loopback.
The renderer receives no launcher-specific IPC commands or plugin permissions.

| Dependency | Pin and licence |
| --- | --- |
| Tauri and Tauri CLI | 2.13.1, MIT or Apache-2.0 |
| Tauri build crate | 2.8.1, MIT or Apache-2.0 |
| React and React DOM | 19.3.1, MIT |
| TypeScript | 6.0.3, Apache-2.0 |
| Vite | 8.4.2, MIT |

The Cloud verification passed `npm ci`, `npm run build`, and
`npm audit --audit-level=moderate` using Node.js 24.22.3 and npm 11.19.1.
Cargo generated the lockfile, verified locked metadata and fetched crates for
both macOS architectures. Native `cargo check --locked` reached the Linux
platform dependencies and stopped because the workspace lacks GLib
development files. The macOS native window and local standalone executable
checks remain pending.
