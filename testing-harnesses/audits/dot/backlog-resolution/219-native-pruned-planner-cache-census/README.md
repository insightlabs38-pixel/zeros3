# D50-I7 / D45-I7: deletion-boundary derived plan-cache census
**Disposition:** held conditional implementation, concrete measured opportunity. DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, exact engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Actual owner optimizer, actual five historical ZeroS3 sources, 512 KiB slices of 2 and 6 separate key families, native overwrite/version histories plus current aliases sharing old content. Populate ordinary cache with complete global analyze plan (no application), prune histories with keep-one, enumerate complete native live manifests before/after and separately confirm no authority records. Derive exact F/E/N keys for the absent content/size under the same normalized policy and fixed executable; no guessing by key prefix or namespace row. Run unchanged native scoped and whole optimizer. In the alternate owned scratch cache copy, remove only those known entries using existing group eviction/tombstones; verify all non-target stored entry payload digests, validate reads of surviving content-only entries, and rerun the same scoped and complete plan.

| actual observed | 2 families | 6 families |
|---|---:|---:|
| pruned historical rows | 6 | 18 |
| distinct content before/after | 9/5 | 28/15 |
| absent distinct content | 4 | 13 |
| all cache entries before | 61 | 219 |
| identified obsolete F/E/N entries | 6 | 24 |
| identified bytes (compressed wire) | 201904 | 654430 |
| same entries after normal scoped pass | 6 | 24 |
| scoped cache physical bytes, stock | 536576 | 2093056 |
| scoped cache physical bytes, reference | 327680 | 1417216 |
| same entries after whole native plan | 0 | 0 |

Two independent runs reproduce entry counts and allocation reductions (39% and 32% in the scoped pass). Exact scoped and complete plan objects equal, same non-target payload digests, whole-source live/alias bytes and deep verification pass. Eviction-only elapsed on the final panel is sub-millisecond; it excludes the full liveness census and cache discovery, so it is not a proposed prune-path latency. No planner speed claim.

Reproduce with exact owner and both tests, Go 1.27, GOMAXPROCS=2, ZEROS3_BACKLOG_219_ROOT pointing to the earlier wholetrace47/corpus source family. All five historical blob SHA-256 values and lengths are recorded in the logs. Run `go test zeros3.go zeros3_backlog_seal199_test.go zeros3_backlog_cache219_test.go -run '^TestBacklogCache219PrunedContent$' -v`. Initial panel and digest/complete-plan confirmation both passed.

**Remaining:** policy/producer identity families, authority bases and shared snapshot/root lifetime, concurrent planner and publication ordering, multi-kind dependency keys and storage amplification of a disposable content-to-entry index. Current scoped drafts only track entries observed by appropriate scoped passes, and the stock complete pass already removes the dead entries in these fixtures. Do not attach an unbounded global scan or a stale reachability assumption to ordinary prune; pursue a bounded deferred exact maintenance census or cache-entry ownership map, measured against normal draft eviction and whole-pass costs. Physical secure deletion is not established or claimed; optimizer cache remains disposable. No native patch.
