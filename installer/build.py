"""Package standalone Nexora installers from a built Fabric mod JAR."""

import argparse
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import zipfile


TARGETS = ("windows/amd64", "windows/arm64", "darwin/amd64", "darwin/arm64",
           "linux/amd64", "linux/arm64")
SOURCE = Path(__file__).resolve().parent


def build(jar, output, targets, go):
    env = {**os.environ, "CGO_ENABLED": "0", "GOTOOLCHAIN": "local", "GOWORK": "off"}
    env.pop("GOOS", None)
    env.pop("GOARCH", None)
    go_root = Path(subprocess.check_output([go, "env", "GOROOT"], env=env, text=True).strip())
    with tempfile.TemporaryDirectory(prefix="nexora-package-") as directory:
        source = Path(directory)
        for source_file in [SOURCE / "go.mod", *SOURCE.glob("*.go")]:
            shutil.copyfile(source_file, source / source_file.name)
        (source / "payload").mkdir()
        shutil.copyfile(jar, source / "payload/nexora.jar")
        version = subprocess.check_output(
            [go, "run", ".", "--version"], cwd=source, env=env, text=True,
        ).strip()
        if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
            raise ValueError("The bundle did not report a valid release version")

        output.mkdir(parents=True, exist_ok=True)
        for target in targets:
            system, architecture = target.split("/")
            name = "NexoraInstaller.exe" if system == "windows" else "NexoraInstaller"
            executable = source / name
            subprocess.run(
                [go, "build", "-trimpath", "-buildvcs=false", "-o", str(executable), "."],
                cwd=source, env={**env, "GOOS": system, "GOARCH": architecture},
                check=True,
            )
            label = "macos" if system == "darwin" else system
            archive = output / f"Nexora-Installer-{version}-{label}-{architecture}.zip"
            with tempfile.NamedTemporaryFile(dir=output, suffix=".zip.tmp", delete=False) as file:
                staged = Path(file.name)
            try:
                with zipfile.ZipFile(staged, "w", compression=zipfile.ZIP_DEFLATED) as bundle:
                    bundle.write(executable, name)
                    bundle.write(SOURCE / "USAGE.txt", "Read me.txt")
                    bundle.write(go_root / "LICENSE", "Go-LICENSE.txt")
                    bundle.write(go_root / "PATENTS", "Go-PATENTS.txt")
                with zipfile.ZipFile(staged) as bundle:
                    if bundle.testzip() is not None:
                        raise ValueError(f"Invalid installer ZIP for {target}")
                staged.replace(archive)
            finally:
                staged.unlink(missing_ok=True)
            print(archive, flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--jar", required=True, type=Path, help="Built Nexora Fabric mod JAR")
    parser.add_argument("--output", type=Path, default=SOURCE / "dist")
    parser.add_argument("--target", action="append", choices=TARGETS,
                        help="Build only this target. Can be repeated.")
    parser.add_argument("--go", default="go", help="Go 1.26 compiler executable")
    args = parser.parse_args()
    build(args.jar.resolve(), args.output.resolve(), args.target or TARGETS, args.go)


if __name__ == "__main__":
    main()
