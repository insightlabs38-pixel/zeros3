# MA48: Bounded exact ranking and cheaper representation group accounting

**Verdict: EFFECTIVE for scoped planner work.** Qualified DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, contiguous rows 83643–84277. Output candidates, tie order, group charges, representation eligibility and planner acceptance did not change.

| Independent area | Measured result |
|---|---|
| Exact bounded top-k plus history hint | 65,536-version synthetic history: 9.09→2.36 MB/op, 560→258 allocations; four rechecks 25.52→7.38 ms. The bounded selector alone is 4.73 MB/op and the hint alone 6.73 MB/op. Sparse 4,096 control also benefits. These are local ranking inputs, not whole optimizer throughput. |
| Exact group dedup reuse | 512 synthetic members/270 refs each: 14.41→9.77 MB/op and about 5,079→479 allocations on recheck. The ordered first-occurrence alternative was faster in this fixture (43.33→26.77 ms) but used 10.60 MB/op; kept separate. Tiny-group clear-map allocation was unchanged. |
| Avoid repeated price work | On six real TAR versions, disabled-skip plan 21.19→14.31 MB/op and 3,869→3,101 allocs in the composed economics lane. No-ratio marginal benefit was smaller; pre-skip reference bytes and plan outcomes stayed exact. Real plan wall time varied too widely for an optimizer claim. |

Exact oracle: 192 ranking cases, 74,799 emitted positions per candidate lane, including equal-score ties, unnormalized fallbacks and candidate eligibility. Both physical price routes returned identical full plan receipts on native TAR inputs. The original ZIP fixture was deliberately preserved as inapplicable to this exact sniffing path; no accept logic changed.
**Qualification:** four complete held-out delta-plan receipts match stock across oldest/newest and limits two/eight, with seven source versions each. Six TAR price/threshold receipts and the positive-but-over-budget guard are exact. Existing scope, indexed discovery, fallback, rep admission and lifecycle checks passed, plus targeted race and standalone. All diffs reconstruct exact tested source; the reference passed a text-only apply check at active DF40 847f6e27. Full root suite and deployed storage were not run.

[Scope](SCOPE.md), [method](METHOD.md), [reproduction](REPRODUCE.md), and [next research question](NEXT.md). Independent patches are alternatives to their reference composition. No development or Duet branch edits.
