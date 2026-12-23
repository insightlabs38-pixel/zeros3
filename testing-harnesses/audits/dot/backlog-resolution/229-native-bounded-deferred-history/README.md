# Bounded replay-only deferred archived history

**Accepted independent native patch** against DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Exact replay engine 4f1b2a7b48d09f39cfbf779afe6c602b412508cd.

Successor to reference 226. Replay-only first-touch of archived history can preserve an owned copy of the completely checked native history row and append a suffix instead of eagerly constructing every archived entry. Point-history accesses materialize the corresponding key; namespace capture, freeze and spill materialize all outstanding rows before existing consumers proceed. Uses the existing full decoder validation and stable generation dictionary, native suffix order, replay bounds and fallback path. No new disk grammar. Maximum deferred-copy accounting defaults to 4 MiB; unadmitted histories follow stock eager behavior. The earlier 32 MiB reference is kept separately, not proposed for integration.

Actual shared persisted checkpoint fixture, same bytes for stock and candidate. Each store was opened, queried for 10% of history keys, then fully scanned and verified against the exact native entry digest. Initial comparison used six rotated observations per shape (32 MiB reference); final 4 MiB engine used three repeats against the same fixture. Final medians, stock six-observation baseline vs 4 MiB candidate:

| Shape | Open ms | Open allocated MB | Open + points + wide view ms | Live heap before wide view MB |
|---|---:|---:|---:|---:|
| 384 x 64 + 2 | 31.20 / 26.50 | 21.55 / 15.09 | 36.41 / 38.59 | 15.08 / 9.93 |
| 128 x 256 + 4 | 37.98 / 30.07 | 25.88 / 17.13 | 42.59 / 44.21 | 19.43 / 12.51 |

Final open wall is 15–21% lower and allocated bytes 30–34% lower; retained heap after open 34–36% lower on these histories. First wide view is slower, allocates more cumulatively, and restores retained heap to stock levels. This is a targeted restart/limited-history-demand benefit, not a general speedup. Small depth8 rows do not defer. Strict budget fallback, spill, checkpoint-disabled, foreground reads/mutation, namespace freeze, shared reopen and concurrent foreground pass final narrow race qualification. Exact digest, current/old history, native prune and reopen/deep checks pass. Eight original DF100/104 focused owner tests including cut/replay and scan tests plus DF45 compiled producer identity passed the broader reference; final narrow compiled identity and independent lifecycle/race tests passed as well. No combined or full gate claim.

Reproduce on exact owner with the native patch and included tests. Use Go 1.27, GOMAXPROCS=2; run fixture preparation and tests as specified in source. Initial reference results, final narrow lane, exact replay and separate broad source retained. Owner DF100/104 tests are from their existing source. The fixture local temporary path is intentionally omitted.
