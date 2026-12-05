# F20 reconciliation

What F20 starts from, checked against the remote branches on 2026-12-05 before the claim.

## Branch state at claim

| Item | State | Checked how |
| --- | --- | --- |
| Audit branch | `audit/df-f7-f14` tip 4e8644d, `F19 close: NEGATIVE_WITH_EVIDENCE` | remote log; F19 STATE.md says closed; no later F19/F20 subject |
| F20 lease | none before 39aa3e2 (`F20 active: claim`) | no `F20` subject on the branch |
| Development | `research/next` 2caeb6b: DF40 active (token cb42186f...), DF39 closed at a87a40f | remote log; DF39 README |
| Main | 2ac9caba60cc050a595cefef7b791aa718803c0e | check only, not used as a baseline |
| Dot | `audit/dot` a2d15d4, MA48 active | read only |
| Engine pin | a87a40f (DF39 close): zeros3.go sha256 4c796ba7..., go.mod 9ecf9246..., Go 1.27.0 | `sha256sum` in a detached worktree |

DF40 is live work, not a stable baseline. Every engine build in F20 is a disposable detached worktree at a87a40f
or at an earlier DF close commit; research lines live only in those worktrees and in `patches/`.

## Earlier claims this audit tests

| Source | Claim | F20 test |
| --- | --- | --- |
| DF24 README | Plan cache keys bind the executable's SHA-256, "so any rebuild starts cold" | builds series: same-directory rebuild, other path, `-trimpath`, doc-only, CLI-only commits (F20-001) |
| DF24 README | Cached analysis is safe: an option publishes only after apply re-encodes it from verified reads and proves it | poisoned-entry variants with valid frames (poison lanes) |
| DF24 README | Optimize CPU 0.21x (dev) / 0.39x (held-out) of cache off, identical plans | static vs off lanes on the F20 trace; plan digests per epoch |
| DF28 README | A complete pass evicts every entry it did not use (pruned contents, superseded bases, another executable) | recurrence epochs (deleted package returns, alias returns) with and without retention |
| DF28 README | Plan cache was 58% of the store after one pass | cache bytes vs store allocation per epoch |
| F18 queue | Plan replay is covered by the plan cache (same-key discovery HOLD) | no change; cited only |
| F19-H03 | Persisting per-key settled verdicts saves later passes | not re-run; cited as a reuse lead in IDEAS (it is long-lived derived state) |
| F19-H01 / F8-002 | HIGH: restored store copy reads 2 of 6 acknowledged objects missing; still open | not re-run in F20; carried unchanged (F20 does not touch copy identity) |

## Prior evidence preserved

F7 to F19 directories are read only. F20 cites F19's `fetch_f19.py` (copied to `code/` unchanged in function),
its read-back exactness test (`zeros3_f19_read_test.go`, compiled unchanged into the F20 test binary) and F19's
maintenance chain order. Nothing under `testing-harnesses/audits/F7` to `F19` is modified.
