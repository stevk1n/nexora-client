# Nexora installer

The offline installer places the bundled Nexora Foundation mod in one
existing Minecraft Java 26.1.2 Fabric game directory. It runs as a standalone
executable. Fabric Loader 0.20.1 or newer and a working Minecraft installation
are prerequisites.

## Install and update

Extract the ZIP for your OS and processor. Close Minecraft and open
`NexoraInstaller.exe` on Windows. On macOS or Linux run
`./NexoraInstaller` from a terminal in the extracted directory. Accept the
displayed default or enter the Game Directory from the Fabric installation's
settings. If the folder has never been created, run the Fabric profile once.

When a new version is available, open its installer and select the same Game
Directory. The installer checks the bundled target and release version before
replacing the previous managed Nexora JAR. The version can only increase.
`--version` prints the bundled version and `--game-dir PATH` selects a
directory without the prompt.

The installer keeps a receipt with SHA-256 digests to recognise the files it
installed. It stages and syncs replacements next to the destination and saves
both old and new digests so an interrupted update can be retried. A byte-for-byte
match can be registered as already installed. If a different JAR was copied
manually, move it out of `mods` before installing. Close other installers
before removing any stale lock. See the packaged `Read me.txt` for recovery.

The ZIPs are unsigned development builds. Receive them from a trusted source.
A receipt tracks local file ownership. Public signed updates would need a
trusted signing key and release channel.

## Package a new version

1. Set the new numeric release version in `client/build.gradle` and build
   the Fabric JAR using the [client build instructions](../client/README.md).
2. With Python 3.12 and Go 1.26, run
   `python3 installer/build.py --jar client/build/libs/nexora-foundation-VERSION.jar`
   from the repository root. Results go into `installer/dist`. Use
   `--target windows/amd64` to build just one platform.
3. Run `go test ./...` and `go vet ./...` from `installer/` and check that
   the new installer updates a test profile with the preceding version.
   Share the ZIP for the appropriate OS and processor after review.

The Foundation CI workflow runs installer tests on Windows, Linux and macOS.
After a successful Fabric build it packages the installer ZIPs as development
workflow artifacts. Before uploading, the Linux runner executes the extracted
x86-64 installer, installs and reinstalls into a temporary game directory and
checks the installed JAR and receipt against the build output. Run the same
check from the repository root on Linux x86-64 after packaging.

```sh
bash installer/smoke-linux.sh installer/dist/Nexora-Installer-*-linux-amd64.zip \
  client/build/libs/nexora-foundation-*.jar
```

Public distribution remains a separate release decision.
