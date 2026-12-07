# LR235: where a no-change optimizer pass puts its bytes

LR233 observed 307,200 B of non-pack storage after an optimizer run that selected no changes. Re-run the exact nginx shared-pin case in independent stores with the normal cache, no cache, and a second warm pass. Measure filesystem allocation by directory, compare every object after reopening/deep verification, confirm unchanged pack allocation and part residency, and reject any applied plan change.

| Optimizer cell | Store allocation | Cache allocation | Wall diagnostics |
|---|---:|---:|---:|
| Before optimizer, all cells | 1,421,312 B | 0 | — |
| Disabled | 1,421,312 B | 0 | 3.19 s |
| Enabled, first | 1,728,512 B | 307,200 B | 3.24 / 3.72 s |
| Enabled, second | 1,728,512 B | 307,200 B | 1.93 s |

The entire allocation delta is disposable `plan-cache/`; all packs stayed 1,384,448 B. Five files carried ~294 KB of logical serialized bytes, so at most ~13 KB here is file allocation rounding. Packing alone would not solve this case, unlike MA397's many-entry control. The second pass recorded two feature and three read hits, **zero writes**, and the same plan. This wall sample illustrates repeated-use benefit, not a general speed estimate. Report cache separately from durable object storage. No cache policy change recommended from this sample.

[Consist (Needell, 2026)](https://doi.org/10.21105/joss.11131) describes separating reusable workflow metadata from artifact materialization. That separation motivates the accounting, not a claim that its mechanism applies to ZeroS3. Reproduce on MA443 using the exact LR222 nginx pair, LR232 compiler helper, and `LR222_INPUT=… go test -count=1 -run '^TestLR235NoChangeOptimizerCosts$' -v`.
