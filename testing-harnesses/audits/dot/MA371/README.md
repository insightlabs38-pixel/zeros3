# MA371: Test a single scan of partially shared manifests

Native test of LR200. A changes-only delta can reconstruct and check its target descriptor from the exact named base frame before reading manifest bodies. The prototype then scans every immutable base manifest once, adding rows to the target inventory only for matching shared manifest UUIDs and full digests. Every chunk length and physical proof still uses the ordinary delta readers. All base manifest checking finishes before any sink callback. No production caller was switched and there is no wire change.

| Native pair | Reopened shared manifests | Base proofs, unchanged | Median ms, baseline → fused | Median cumulative MB |
|---|---:|---:|---:|---:|
| One replacement | 127→0 | 127 | 4.22→3.85 | 1.85→1.68 |
| Half replacement | 63→0 | 64 | 4.26→4.21 | 1.87→1.79 |
| No overlap | 0→0 | 0 | 4.91→5.26 | 1.91→1.85 |
| Dense delete-only | 11→0 | 1 | 69.21→40.69 | 26.59→14.84 |

Ten samples per arm in two native suite runs. Full verification stats and actual reused/novel payload counts match the MA370 reader. In the half case, one restored exact payload received a different manifest UUID, hence 63 shared manifests but 64 base payload proofs. The retained initial receipt used a wrong 64-manifest fixture expectation, not a verified reader failure. The dense stress shape uses 12 independent manifests over one real chunk, one manifest removed. These timings do not imply a gain at 50%+ changes, and may be sensitive to fixture cache state.

Preserve the prototype, not the default. The no-overlap arm has a 7% median slowdown and the deferred resolver still rebuilds the base ref list it already checked. The descriptor-validation-first ordering can also change which error is surfaced for a doubly invalid artifact. An optimized native path should reuse the validated base refs, test mixed dense/unique patches and validate verify/import against failed base scan and publish/cleanup before promotion.

Apply deferred-ablation.patch after MA370, and copy the scoped native test alongside MA370's test in the MA355-migrated root suite. Invoke go test -v -count=2 -run '^TestMA371PartialOverlap$'.
