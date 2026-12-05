# F20 state

- Batch: F20 Long-Lived Analytical Reuse and Semantic Cache Economics
- State: **active** (claimed 2026-12-05T07:52Z)
- Run token: 1c8d3b291a10ec1c11d029c5e9de54b4
- Lease-until: 2026-12-05T08:54:33Z
- Audit branch tip at claim: 4e8644d (F19 close: NEGATIVE_WITH_EVIDENCE; terminal close verified on remote)
- Primary source pin: a87a40f (DF39 close, DF39_PARTIAL); engine zeros3.go sha256 4c796ba7, go.mod 9ecf9246
- Development state at claim: research/next 2caeb6b (DF40 active, token cb42186f..., not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e
- Dot: audit/dot a2d15d4 (MA48 active), read only
- Toolchain: go 1.27.0 (auto-downloaded by the go command on first use in this container, per go.mod)
- Host: 4 vCPU, 15 GiB RAM, about 30 GB free disk

## Next step
Run the 24-epoch dev lifecycle lanes (off, static, current executable binding, semantic identity, stale-digest
mutant, kind masks), then the retrospective over real DF24..DF39 commits, then HOLDOUT.md.

## Progress
- 2026-12-05T07:52Z: claim.
- 08:10Z: startup reading done; plan-cache identity mapped (binds executable SHA-256; Go VCS stamp and build path
  make every commit, even doc-only, a cold cache). Static closure identity tool built (code/pcident). Research
  build series made in a disposable worktree on a87a40f (never pushed). Dev corpus and 2569-op trace ready.
