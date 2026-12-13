# MA2737: make maintenance progress under a fixed staging cap

Both source stores contain 31 real source packs after pruning, with
the same 64 live objects. Stage cap is 160 KiB, replacement encoding
raw, and target pack size 96 KiB throughout. This changes no engine code.

| Input/selection | Passes (incl. final no-op) | Deferred | Peak written per successful pass | Final packs |
|---|---:|---:|---:|---:|
| raw / unbounded | 3 attempted | 3 | none | 31 |
| compressed / unbounded | 3 attempted | 3 | none | 31 |
| raw or compressed / two source packs | 17 | 0 | 63,806 B | 16 |
| raw / 128 KiB source-byte limit | 31 | 0 | 31,943 B | 30 |
| compressed / 128 KiB source-byte limit | 9 | 0 | 125,504 B | 9 |

All unbounded deferrals were atomic: no pack wrote, retired or
changed, and no temporary pack survived. Both bounded policies
retired all 31 source packs and reopened/deep-verified the exact
retained bytes. The adaptive input harness never needed its halving
branch at this cap. Same nominal caps priced quite different input
cohorts depending on old encoding. Use an input selection limit as
well as the hard stage limit; it can trade pass count and output
fragmentation. This is not a guarantee that any one oversized
source can be rewritten under an arbitrarily small stage cap.
