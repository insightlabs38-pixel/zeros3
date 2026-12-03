# F15 state

- Batch: F15 Fundamental compression and redundancy frontier
- State: **active** (claimed 2026-12-03T09:03:38Z)
- Run token: ac272c7bf869e136d96b0b36f4cd4066
- Lease-until: 2026-12-03T09:55:39Z
- Audit branch tip at claim: 244ebfc (F14 close: LIMITED)
- Predecessor: F14 closed LIMITED at 244ebfc (terminal close verified on remote)
- Primary source pin: e8e86c5 (DF27 close, newest closed development batch)
- Development state at claim: research/next 8915546 (DF28 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F14 closed. Coordinator assignment: F15 only, no successor claim; owner away.

## Next step
Adaptive start: read F9/F13/F14 reports and DF28-DF31 progress, write RECONCILIATION.md, build gap panel.

## Progress
- 2026-12-03T09:12Z: panel fetched and pinned (code/fetch_panel.py, raw/inputs_manifest.tsv): 13 families, 5,604 objects, 294 MB; dev 8 families, holdout 5 families (frozen, not opened before confirmation). TypeScript and caniuse hashes equal the DF20/F9 pins.

## Decisions made while the owner was away
- Primary baseline e8e86c5 (DF27 close). DF28 heads are provisional.
- yq/grep/sed/busybox are unreachable here (GitHub releases 403, GNU/busybox mirrors refused); a Go ELF family (@esbuild/linux-x64) and a Rust .node family (rollup, holdout) come from the npm registry instead.
- External controls installed in a scratch venv from PyPI: zstandard 0.23.0, brotli 1.1.0, pyppmd 1.1.1 (outside engine runtime).
