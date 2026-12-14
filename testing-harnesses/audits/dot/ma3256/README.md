# MA3256: Outside-lock reservation helps dense allocation, not every tail

Use a short census of at most 128 entries to choose a capped
allocation outside Store.mu, then validate and capture from the
fresh locked view. Direct tests insert an earlier key after the
census and remove the bucket after the census: the resulting
page/error reflects only the final view. All arms still use
the selected partitioning and direct XML.

At 65,536 matches, estimated capture allocations fell from
2.777 MB to 0.533 MB per call (inside reserve: 0.679 MB).
At 57,344 matches, outside allocation was 1.352 MB versus
2.170 MB stock and 0.679 MB inside. Sparse-to-half-full cases
had effectively unchanged allocated bytes. Three method repeats,
two independent stock ordering controls.

| LIST gap / page | Scheduled writer p95: stock / outside / duplicate / inside |
| --- | ---: |
| 15 ms / 32 | 15.96 / 7.19 / 10.74 / 11.78 ms |
| 15 ms / 1,000 | 26.31 / 6.54 / 12.09 / 6.12 ms |
| 36 ms / 32 | 9.32 / 13.89 / 205.79 / 6.27 ms |
| 36 ms / 1,000 | 11.57 / 173.08 / 13.66 / 8.19 ms |

Medians of four p95 traces. Outside allocation reduced the 15 ms
writer medians, but 36 ms/1,000 scheduled LIST and writer tails
both worsened. Control extremes remain noisy; allocating off-lock
alone does not clear the writer gate. Keep **no default**.

1,280 normal and 320 race signed LIST bodies matched stock;
2,304 normal and 576 race signed Create/Abort pairs succeeded.
Census/revalidation controls passed in both lanes. The roster
is synthetic, not a durable large-store performance claim.
