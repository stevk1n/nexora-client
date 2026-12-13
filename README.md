# Nexora Client
**Minecraft. Reimagined.** | v0.0.1 Foundation in development

Nexora is an independent Minecraft Java client project with a planned standalone launcher, built-in modules, third-party Fabric mods, deep interface customisation and teach-by-demonstration gameplay automation. The initial target is Minecraft **26.1.2**. Foundation includes a Fabric boot check, a profile contract, an offline installer and a macOS-first launcher window scaffold.

## Start here
1. Read `AGENTS.md` and `START_HERE.md`.
2. Read the specifications in `docs/`, including `DECISIONS.md` for confirmed versus proposed choices.
3. Inspect the two PNG concept boards in `assets/concepts/`.
4. Review the [current development report](docs/STATUS.md) and the [Foundation backlog](docs/ROADMAP.md#foundation-backlog) before starting the next task.

## Run the local checks

From the repository root, with Python 3.12:

```sh
python -m venv .venv
.venv/bin/python -m pip install --require-hashes -r tests/requirements.txt
.venv/bin/python -m unittest discover -s tests -v
```

On Windows use `.venv\Scripts\python.exe` in place of `.venv/bin/python`.
See the [Fabric build and desktop boot procedure](client/README.md) for Java 25 setup.
For a simpler local install and update flow, use the [offline installer](installer/README.md).
See the [launcher window smoke procedure](launcher/README.md) for the separate macOS check.

## Specification index
- `docs/PRODUCT.md`: product and feature inventory
- `docs/LAUNCHER.md`: launcher, Modrinth, profiles and diagnostics
- `docs/DESIGN.md`: UI and brand references
- `docs/AUTOMATION.md`: recording, replay, adaptation and restrictions
- `docs/ARCHITECTURE.md`: proposed stack, boundaries, security and legal review
- `docs/ROADMAP.md`: phased delivery, acceptance gates and first backlog
- `docs/TEAM.md`: multi-agent operating model
- `docs/QUALITY.md`: testing and release rules
- `docs/DECISIONS.md`: decisions and unresolved questions
- `docs/SOURCES.md`: official references to recheck
- `docs/STATUS.md`, `docs/BUGS.md`, `docs/INNOVATION.md`: test report, defects and proposals
- `CONTRIBUTING.md`, `CHANGELOG.md`: engineering process and history

The concept images are the approved visual references. The repository keeps
Minecraft runtime files and account data outside the working tree.
