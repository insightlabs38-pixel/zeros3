# MA1349: common raw-probe callback is exact but not a clear default refactor

The experiment gives the original indexed sampler and new dense
sampler a shared probing loop, with a callback providing each
already-selected row. The four combinations agree exactly on
estimates, payload bytes and budget behavior over 84 groups.

The callback did not materially affect allocation. Under a full
budget, the dense 65,536-entry arm was faster at the median
(6.08 → 5.63 ms) but won only 4/7 pairs. The indexed 128-entry
arm was slower at the median (0.97 → 1.11 ms), winning 3/7.
The 2,048-entry dense arm was mixed. There is insufficient evidence
to introduce this callback into the ordinary small-index path.
Keep the qualified MA1345 engine patch unchanged. A narrower
shared record-read helper is a future maintainability option.
