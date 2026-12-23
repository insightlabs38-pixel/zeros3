# F47-I4: closure-aware parity allocation under fixed external budget
**Disposition:** held strong policy evidence, not a native placement change. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Two actual native stores with 600 distinct referenced manifest UUIDs each, real segment pack inventory (26/19 packs), independent native deep verification and absence of authority records. Dense independent small objects mixed with large objects/control, then small-body-sharing and retained-version profile with actual snapshot. Every direct manifest and chunk reference is present in the actual native pack inventory (no uncoded loose reference in these fixtures). Enumerate exact candidate pack memberships per required digest, including alternative copies. For 8 logical domains use actual native configured geometry for 4+2 and 4+3, native new-set placement start from pack ID, and native allocated-size model. A manifest is unavailable only when at least one required part has no available pack. Count distinct manifest loss and logical byte weight separately (not number of snapshot appearances or annual data loss). Every policy receives at most 5% of baseline modeled physical redundancy allocation for extra parity. Enumerate all 28/56/70 two-/three-/four-domain omission masks; greedy optimizes exact count on three omissions only, then reports untrained four-omission severity.

| profile / policy | added allocation | mean lost manifests, 3 omissions | mean, 4 omissions |
|---|---:|---:|---:|
| independent baseline | 0 | 218.57 | 473.46 |
| independent records/byte | 1.966 MB | 156.68 | 424.23 |
| independent roots/cost | 1.966 MB | 156.36 | 424.34 |
| independent largest | 1.966 MB | 156.29 | 424.40 |
| independent greedy | 1.966 MB | 155.50 | 424.31 |
| shared baseline | 0 | 339.50 | 561.69 |
| shared records/byte | 1.618 MB | 298.11 | 543.94 |
| shared roots/cost | 1.630 MB | 163.50 | 507.63 |
| shared largest | 1.712 MB | 163.61 | 503.69 |
| shared greedy | 1.630 MB | 163.14 | 507.49 |

Baseline external allocated-price model 41.39/38.08 MB; every policy and all two-domain masks retain all referenced manifests. In the shared case, density upgrade has 12% lower three-omission mean; roots/cost and greedy roughly 52% lower, with similar added budget. Weighted logical lost byte sum for three omissions (shared) 639.61 MB baseline, density496.16, roots463.34, greedy456.79. Four-omission count reduction smaller and rankings shift; exact greedy worst three-omission 261 versus baseline570, density562. Full weighted worst and raw results in panel. These are conditional counts over enumerated failure sets, not a calibrated probability distribution or actual off-device survival. Geometry/price modeling only, no protected sets rewritten, no independent physical domains tested.

[Research context](literature.md) covers entity-size reliability metrics, per-item adaptive coding in D-Rex 2025 and I/O-friendly repair in LESS 2026. The native density ordering is already implemented for protection priority; unequal parity policy needs joint closure/byte weighting, real provider topology/recovery/traffic, bounded re-encoding when root lifetimes change, configuration and status semantics. Count-versus-byte objectives need explicit operator semantics; do not silently decrease configured protection. Follow-up on prospective closure churn and upgrade stability, plus equal-budget byte-specific objective. No native change.

Reproduce with exact owner and both tests, Go1.27, GOMAXPROCS=2: `go test zeros3.go zeros3_backlog_seal199_test.go zeros3_backlog_prot228_test.go -run '^TestBacklogProt228Density$' -v`. Initial fixture type-name compile error preserved; final build and panel passed.
