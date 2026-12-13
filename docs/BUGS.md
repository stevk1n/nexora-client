# Bug tracker

Severity follows the founder's P0–P4 scale in [Quality](QUALITY.md).

## NX-BUG-001 · P3 · Resolved

| Field | Record |
| --- | --- |
| Component | Shared launcher profile contract |
| Reported by | QA, NX-009 |
| Reproduction | Validate a profile name consisting solely of U+0085 or U+FEFF with the original `\S` rule in Python Draft 2020-12 validation and Node ECMAScript regular expressions. |
| Expected | Blank names receive the same validation result on both engines. |
| Observed | Python accepted U+FEFF and rejected U+0085. Node accepted U+0085 and rejected U+FEFF. |
| Cause and fix | Regular-expression engines classify Unicode whitespace differently. The lead replaced the shorthand with explicit ranges and added regression cases. |
| Retest | QA repeated the full suite and cross-engine checks. All seven tests passed and both engines agreed on Unicode whitespace and length boundaries. |

External dependency access is a build-environment blocker tracked in
[the Foundation report](STATUS.md).

## NX-BUG-002 · P3 · Resolved

| Field | Record |
| --- | --- |
| Component | Installer duplicate mod detection |
| Reported by | QA and Security, NX-014 and NX-015 |
| Reproduction | Put a dot-prefixed Nexora JAR or a Nexora file ending in capitalised `.JAR` in the profile's mods directory. |
| Expected | Install proceeds because Fabric ignores both names. |
| Observed | Installer incorrectly reported an already present active Nexora copy. |
| Cause and fix | Installer used a case-insensitive extension check and included hidden names. It now skips dot-prefixed names and checks the same case-sensitive suffix as Fabric. |
| Retest | Installer tests verify both disabled names are preserved and a loadable duplicate is still detected. |
