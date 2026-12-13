# Fabric client boot check

This isolated build targets Minecraft Java Edition **26.1.2**. The
client-side entry point emits a startup marker for the developer to observe.
Fabric API is optional for this check and is omitted from the build.

## Build and test locally

1. Install a JDK 25 and set `JAVA_HOME` to it. Use a development machine with
   access to Gradle, Fabric Maven, Maven Central and Mojang's official game
   metadata, libraries and asset endpoints.
2. From this directory run `./gradlew --version` and confirm Gradle 9.8.2 and
   Java 25. Run `./gradlew --no-daemon clean build`. On Windows use
   `gradlew.bat` for each command.
3. Inspect `build/libs/nexora-foundation-0.0.1.jar` with
   `jar tf build/libs/nexora-foundation-0.0.1.jar`. Check for
   `fabric.mod.json` and `dev/nexora/foundation/NexoraFoundation.class`.
4. On a machine with a display run `./gradlew runClient`. Confirm Minecraft
   26.1.2 and Fabric Loader in `run/logs/latest.log`, the title screen, and
   exactly one `Nexora Foundation client entrypoint initialized` marker in
   process output. Exit from the title screen and confirm a clean exit.
   Record OS/GPU, Java and loader versions, redacted output and the result.
5. After the dev check, test the JAR in a separate Fabric 26.1.2 game directory
   via the official Minecraft Launcher with a legitimate owner account.
   Keep account data and game files on the test machine. This check is
   separate from a future Nexora sign-in and launch feature.

GitHub Actions passed the Java 25 Loom build and packaged the Foundation JAR.
The managed Cloud environment cannot reach Fabric Maven. The graphical game
boot is pending. See the [Foundation report](../docs/STATUS.md).
