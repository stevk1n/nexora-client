# Studio and Flow — flagship specification
## Core experience
The player presses Record, demonstrates an action or routine in Minecraft, presses Stop, names/saves the recording, then plays it back or loops it. This is the confirmed differentiator. Example: walk to a crop row, harvest/replant, walk back to a chest, deposit items. It must be possible to perform the task once instead of scripting it from scratch. No requirement for neural-network training; deterministic replay first, semantic interpretation later.

## Recorder and timeline
Record scoped in-game input events (movement, camera orientation, key/button transitions, hotbar selection, block break/place, container actions), tick-relative timing, position/orientation, dimension and relevant action preconditions/expected outcomes. Do not capture OS/global keystrokes, passwords, chat text or external account data. Provide record indicator, pause/stop, name/tags, duration, timeline inspect/edit/delete/reorder, trim, playback speed within safe limits, loop count and local library/import/export. Store versioned bounded data files; validate imported routines as data, not executable code. Exclude unnecessary sensitive data; no automatic upload.

## Playback tiers
1. Exact: deterministic input/tick sequence; validate starting context and pause on mismatch. Release held inputs on interruption. Do not assume perfect outcomes with lag or terrain changes.
2. Relative: translate actions to a new starting location/orientation only when context permits; validate target blocks and inventory. Pause if ambiguous.
3. Adaptive: convert recorded events into explicit goals/preconditions, navigate and recover using a pathfinding adapter when compatible; bounded retries/timeouts and clear failure reporting. Baritone is a proposed adapter, not a dependency of the basic recorder. Verify 26.1.2 build and licence before adopting. Do not downgrade target if unsupported; provide unavailable state or defer.

## Runtime boundaries
Single-player enabled only with deliberate user action; multiplayer automation disabled by default and requires explicit permission from server operator plus user activation. Never circumvent server checks or conceal automation. Competitive profile must not load automation code where feasible; no PvP combat automation or unattended competitive play. Stop on disconnect/world change, death, unsafe state, unexpected GUI, user override or emergency key; clear all synthetic inputs and queued tasks. Pause on lack of resources, invalid inventory, obstructed route or danger; no automatic resumption after crash. Visible state and limits. Separate config from ordinary PvP HUD.

## Architecture proposal
Tick-based recorder → versioned recording store → timeline → replay state machine → validated game-action adapter. Optional `Pathfinder` interface (navigate/cancel/status) → Baritone adapter. States: idle, recording, ready, playing, paused, completed, failed, cancelled. Keep pure scheduling/state logic testable without Minecraft, game API bridge isolated. Use client-thread-safe interactions, explicit input ownership, fail closed on mismatches.

## Acceptance sequence
A. In a private test world record a short movement + hotbar routine; reload file and replay once from equivalent state. B. Stop mid-action releases input immediately; invalid import rejected; context change pauses/cancels; competitive profile rejects activation. C. Demonstrate crop/chest routine with bounded loop and outcome checks. D. Relative replay tests from different positions. E. Adaptive navigation around obstruction only after compatible pathfinding verified. F. Timeline and sharing. Future task chains, conditions, mining/building/farming goals remain proposals, not initial commitments.
