# MA2246: Isolate raw record scratch from origin-server allocations
DF81 builder-only holdout of the MA2243 direct view. Authentic sealed nginx and
zstd packs and an existing LZRC pack fixture. Bring packs into memory before
measurement, compare copied versus borrowed bytes at bundle offsets 0 and 838849,
and compare every emitted read-index byte to original. Four passes per run,
seven paired rounds per lane; all 42 receipts have exact index output.

| Lane | Median allocated bytes, copy → view | Median paired CPU | Copies avoided per trial |
|--|--:|--:|--:|
| nginx | 4,980,576 → 1,015,632 | 0.943× (6/7 better) | 19,676,240 bytes |
| zstd | 6,748,368 → 1,298,128 | 0.919× (5/7 better) | 37,770,512 bytes |
| LZRC | 1,127,552 → 1,127,552 | 0.992× (5/7 better) | zero |

Raw-pack scratch was real and the blocked LZRC control did not take the path.
The ~80% reduction applies to isolated builder allocations only. MA2243 actual
offload wall was essentially unchanged and total allocation mixed during the
end-to-end localhost fixture. Evaluate the direct view as a standalone builder
memory patch, not as a whole-offload speedup.
