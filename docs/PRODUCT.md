# Product specification
## Vision and confirmed requirements
Nexora is a premium, independent Lunar-style client with more customisation and features. Founder approved the name and logo/launcher concept, Minecraft Java 26.1.2, standalone launcher, broad built-in mod suite, arbitrary compatible user Fabric mods, in-launcher Modrinth search and install, and record-and-replay automation. Professional coordinated multi-agent development is desired. Aim for an accessible free core; monetisation and licence of our code are not yet decided.

## Product surfaces (working labels)
Launcher (install/play/account management), Core (built-in modules), Hub (Modrinth), Canvas (HUD), Studio (record/edit/replay), Flow (adaptive playback/pathfinding), Pulse (performance and analytics), Themes, Connect (later social), Labs (experimental). Labels may be refined.

## Feature catalogue — scope candidates, not implemented
| Area | Target features |
|---|---|
| PvP | Armour and potion HUD, cooldown/attack indicator, hit colour, damage tilt, combo counter, crosshair, keystrokes, CPS, permitted reach display, Hotbar Efficiency Tracker, Smart Refill Reminders, Critical Alerts, post-fight analytics |
| General HUD | FPS, ping, coordinates, clock, speed, direction, durability, inventory info; draggable, scalable and independently configurable |
| Visuals | Zoom, brightness, freelook, motion blur, block overlay, custom skies, item physics, particles, animation settings, shaders and dynamic lighting where compatible |
| Survival | Waypoints, durability alerts, shulker previews, tooltips, inventory HUD, screenshot manager |
| Quality of life | Toggle sprint/sneak, chat customisation, profiles, keybinds, notifications and screenshots |
| Performance | Investigate Sodium, Lithium, ImmediatelyFast, FerriteCore, entity culling, Iris; verify actual versions, licences and interactions. Benchmark rather than promise FPS gains |
| Customisation | Full colour/theme/font/opacity/scale controls, HUD drag/resize/rotation, snapping, alignment, grouping, animations, custom wallpapers, main menu layout, theme import/export and server profiles |
| Automation | Teach by demonstration, exact/relative/adaptive playback, loop limits, timeline, conditions, task chaining, emergency stop, saved library and optional Baritone |
| Extensibility | Independent Fabric mod loading and future documented module API/community widgets |
| Later | Replay/video tools, social/friends/private messaging, Discord integration, capes, wings, hats, emotes, cosmetics, community themes |

Server rules vary, including ordinary PvP utilities (e.g. freelook or certain displays). No assumption of universal server approval. Disable disallowed features by profile; competitive profile should omit automation modules at launch, not just hide them. Core features remain independent of Lunar. Aim for comparable breadth over time, not a literal copy or 75+ features in the initial release.

## Previously selected HUD defaults
Cyan accent; 65% background opacity; 100% scale; Switch Accuracy, Smart Refill and Critical Alerts enabled; Hotbar Speed and Last Switch disabled; combat-only mode off. Critical Alerts: compact low-supply notices; prominent critical shortage/emergency alerts. Each widget individually movable. Carry these forward as proposed Nexora defaults from earlier PvP planning; founder may revise.
