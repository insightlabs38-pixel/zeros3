# MA2902 · Hold a smaller default locator reopen buffer

Same sealed DF91 MA2884 locator patch; alternate 1 MiB versus
256 KiB section readers. Actual ext4, 4,352 packs, 1,114,112
persisted records and two runs at the native threshold. All 168
signed ranges and the physical pack tree matched.

256 KiB saved 1.57 MB of allocations per open (10.9% in all pairs).
Warm CPU/wall paired medians were 0.942×/0.966× (6/7 and 7/7).
Page-cache-cold CPU was mixed and median wall rose to 1.138×
(3/7 wins). It issued 14 section reads versus five, with equal
input semantics. The warm/evict lanes confirmed 16,440 sampled
pages resident or zero per repetition; they do not attest to
device cache eviction. Hold the default rather than generalizing
the warm-space benefit into a cold startup improvement.

Reproduce with `bash ma2902/run.sh`. Earlier compile-only attempt
missing the fixture helper was excluded.
