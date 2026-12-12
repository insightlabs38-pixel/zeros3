# MA2053: exact DF81 frame bookkeeping

Apply `df81-exact-frame-bookkeeping.patch` to `4074ce8cc838b1dfee37962979978d1adcefa1ea`
(engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`). Result:
`ea18d054a80efd87d54ca1696aa1ecacad107056`. The portable script stages a pristine
copy with zero fuzz and verifies that Git blob. Give it the pinned LR631 archive
directory as a third argument to run the focused cross-policy release test.

- Don't collect planner copies when no caller asks for a layout; reserve exactly
  the copies that will be kept when it does.
- Reserve the whole framed envelope once its payloads and table are known.
- Don't run demotion when policy disables it. No additional pass when enabled.
- No new on-disk mode, alternate-frame selection change, dependency, or default.

Nine actual changed release members, each under 16 combinations of full/lean,
dictionary off/on, demotion off/on, and alternate framing off/on, produced identical
envelope and ordered-copy-layout digests on separate pristine and patched binaries.
All 144 cases restored the exact release member. DF45 regenerates the O/P
definition/source stamps; only the O/P definition hashes changed. Those definition
hashes are not an on-disk format change. O/P plan-cache entries are re-keyed. Compare old/new packed bytes separately
when integrating with unrelated producer edits. MA2051's timing is a screening
result, not a whole optimizer or store throughput claim.

Qualification: eight focused tests passed, and one separate-corpus fixture was
skipped. Race instrumentation retained five completed tests from the 220-second
wrapper limit and passed both unfinished cases in a separate 39-second run.
Both canonical Linux builds passed (amd64 and arm64). The portable staging script
applied the published patch to a clean pinned package and matched the engine blob.
