# MA1334: preselect the 16 sample ranks without a prefix array

DF71/72 raw sampling still uses the same checked index load,
live filtering, random draws, budget order, compressor, and
record verification. The trial maps sorted draw positions to
record indices, then probes in the old order. Estimates, payload
bytes and deferrals agreed in 84 matched groups across three
record distributions and four budgets.

| Pack record geometry | Baseline B per sample | Ranked B per sample |
|---|---:|---:|
| 65,536 × 128 B | 4,987,107 | 4,536,547 |
| 2,048 × 4 KiB | 372,117 | 357,776 |
| 128 × 64 KiB | 303,283 | 302,387 |

These are median allocated bytes under the full pass sampling
allowance, over seven rounds. The 9% dense-control allocation
win did not repeat as a stable CPU gain; 4 KiB records saved
less than 4%. Full index validation still dominates the dense
case. Preserve the test-only rank-sorting experiment rather
than adding a product variant now.
