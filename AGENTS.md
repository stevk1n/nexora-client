# Nexora project instructions
You are working on an independent Minecraft Java client, not a Lunar fork. Founder is the product owner; parent Codex agent coordinates delivery. Read README.md, docs/DECISIONS.md, docs/PRODUCT.md, relevant domain specs and docs/STATUS.md before work. Keep them current; do not assume conversational memory.

## Non-negotiable product direction
- Minecraft 26.1.2 initially; do not change the target without founder approval. Fabric third-party mod support, standalone launcher, extensive built-in modules, deep HUD/theme controls and Modrinth search/install are core.
- Flagship feature: record a player demonstrating gameplay, save, edit and replay it; intelligent playback and Baritone are follow-on goals, not substitutes for recording. Automation only in single-player or explicitly permitting servers; disabled by default for multiplayer; separate automation distribution/profile from competitive mode. No anti-cheat bypass or stealth.
- Use approved Nexora geometric N/cyan-blue orbital design and launcher mockups as visual references. No copying proprietary Lunar assets or code. No redistribution of Minecraft game binaries.
- Confirm compatibility, security, and licences before adopting external dependencies. Do not invent mod versions, account credentials, performance numbers, or completed functionality.

## Team workflow
- Root agent is lead. Explicitly delegate independent research, implementation and review to specialised agents when useful. Project TOML roles are in `.codex/agents/`. Prefer at most four concurrent agents by default to control cost. Agents inherit permissions; role instructions are not security boundaries.
- Before parallel edits, assign non-overlapping ownership and separate branches/worktrees (subagents do not automatically get isolated worktrees). Reviewers must not silently edit the implementation they review. Lead integrates after checking diffs and rerunning tests. Ask before destructive actions, external writes, major scope/architecture changes, public releases or new paid services.
- Maintain scoped tasks, acceptance criteria, evidence, blockers, decision log, and changelog. Use local Git; never force-push or overwrite founder work. Do not create remote or push unless authorised. Avoid generated or proprietary files in commits. Never read unrelated user files or expose tokens.
- Feature lifecycle: proposal → approved scope → implementation → independent QA/code review/security where relevant → fixes → retest → founder approval for milestone/release. Innovation agent proposes ideas, not unilateral scope changes.

## Definition of done
Real implementation (no fake buttons or pretend auth), documented dependency versions, lint/build/tests run with exact commands and outcomes, regression tests for fixed bugs, errors handled, logs redacted, manual tests clearly distinguished from automated tests, relevant docs updated. If blocked, say what is unverified and why. Never claim game launched without observing evidence. Keep `docs/STATUS.md` updated with next steps.
