# Design system — working brand V1
Approved references: `assets/concepts/brand-concept.png` and `assets/concepts/launcher-concept.png`. Geometric N, cyan-to-blue gradient, orbital ring; midnight surfaces, restrained glow, cinematic Minecraft-style backgrounds. Working tagline: Minecraft. Reimagined. Verify trademark/name/domain availability and usage guidelines before public distribution. No production vector or app icon yet; redraw clean SVG, monochrome, transparent and small-size assets for approval. Never use the whole concept board as an app icon.

| Token | Proposed value |
|---|---|
| Accent | #00D9FF |
| Secondary | #2563EB |
| Background | #090D15 |
| Surface | #1A2230 |
| Text | #F5F7FF |
| Headings | Geist |
| Body | Inter |

Use shared semantic design tokens, not hard-coded colours; check font licences. Sidebar, clear active state, large Play CTA, dark cards, consistent icons and restrained animation. Prefer legibility over neon effects. Launcher Hub has search/filter bar and cards; My Mods has profile selector, toolbar and table with status/toggles. Responsive layouts, keyboard navigation, focus indicators, reduced motion, contrast and useful errors. Design at actual window sizes; test DPI scaling and long labels.

## In-game interface (not visually approved yet)
Dashboard/favourites, module categories and search, HUD editor, Studio, themes, profiles, settings and diagnostics. HUD editor: drag/resize/scale, optional rotation, snap/grid, align/group, preview, undo/reset and save; separate widget styles and global theme. Respect Minecraft UI scale and avoid expensive blur by default. Studio: visible record state, timeline, playback controls, active action, safety status, emergency stop. Produce a dedicated design proposal before full implementation.

## Proposed Foundation launcher views

Reuse the approved midnight sidebar and cyan active state. Home shows the
active profile and Minecraft Java 26.1.2 with Fabric. Its primary action
opens Profiles or creates the first profile. Profiles supports real create,
rename, cancel and explicit selection with a visible profile kind. Add news,
account, Hub and play actions when their corresponding functionality exists.

Dark text on cyan measures 11.45:1. Pale text on secondary blue measures
4.83:1. Dark text on that blue measures 3.76:1, so use it for accents and
pair blue controls with pale text. Use visible focus, a labelled active
marker, status announcements, actionable errors and draft retention on failed
save. Verify the design at native window sizes and across keyboard and DPI
settings in the [desktop checks](QUALITY.md#desktop-and-account-checks).
