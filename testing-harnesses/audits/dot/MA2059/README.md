# MA2059: make dictionary negative filters proportional to the work

Pinned DF80–81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
The stock negative filter allocates 2 MiB before it knows if there are any needed
grams. The probe compares stock, delayed stock-width, and delayed 32-bits-per-gram
rounded to a power of two (4 KiB minimum, 2 MiB maximum). Same multiplicative
hashing and exact map checks; direct tests cover padding, last legal gram and
the cap that marks extremely common grams unhelpful.

All 81 encoder configurations matched exact envelopes and layouts. Delayed
stock-width was roughly neutral. Adaptive allocation ratios were 0.884
(window-only), 0.941 (three dictionaries), 0.965 (full coders), with respective
time ratios 0.937, 0.929, 0.983. All nine allocations per lane fell. Test together
with MA2056/MA2057 before shipping; matching bytes do not establish timing
non-regression for all corpora or near-saturated filter thresholds.
