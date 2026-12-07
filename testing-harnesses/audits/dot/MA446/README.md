# MA446: bound replay scratch without mistaking it for the primary cost

Two separate native candidates: pre-grow the reconstructed-frame output sink (at most 32 KiB), or reuse the newest cross-piece source join within a request (only spans at most 32 KiB). Test stock, each candidate separately, and both together. The served reader already shares verified chunk bodies within a request; the join optimisation does not alter that cache. Validation, frame-digest checks, range result and archive representation are unchanged.

Run base→buffer→stitch→both, then reverse, using the exact LR234 authentic Lua/nginx authority fixtures. Each of eight binary runs performed 4,608 timed and checked 4 KiB requests across cached/uncached and CDC/32/8 KiB shareable layouts. All tests passed without CDC fallback. The cold label covers process caches only.

| Example cell | Stock B/read | Buffer only | Join only | Both |
|---|---:|---:|---:|---:|
| Lua warm, CDC | 1,045,812 | 1,037,622 | 1,045,918 | 1,043,172 |
| Lua warm, 8 KiB | 749,701 | 745,282 | 734,908 | 734,568 |
| nginx warm, 32 KiB | 779,608 | 781,974 | 786,027 | 792,082 |
| nginx cold, 8 KiB | 1,268,905 | 1,278,735 | 1,268,604 | 1,269,616 |

Across all cells, combining both changes moved allocation by about −2.0% to +1.6%. No stable end-to-end speedup. The inner bitwriter already emits to the sink in ~32 KiB chunks; pre-growing the separate sink can change little while still allocating and copying it. Cross-piece joins are not a sufficiently large cost here. No patch selected. A narrower test should eliminate the final copy only when the inner buffer is still a single chunk, rather than allocate that sink earlier.

Reproduce using the exact MA443 overlay and LR234 test/inputs. Apply each patch independently to that base (`both.patch` is already combined), build the native test binary, and run `-test.run '^TestLR234AuthorityBasisRangeCost$' -test.v` with the same LR222 input and resources. The logs and SHA manifests record the matched run.
