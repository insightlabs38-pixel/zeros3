# MA1562: configured remote cache split is not actual cache pressure

First native follow-up to [LR523](../LR523/RESULT.md).
Four release-derived objects (raw archives and native repacked
source tar) served 1,920 exact signed ranges while configured
metadata/page totals stayed at 512 KiB. Compare metadata shares
16, 128 and 256 KiB on cyclic and skew traces.

The fixture's cold re-encode combined its indexes into one
141,407-byte wire index. The current index cache deliberately
keeps one oversized entry, so all three settings retained the
same index. Only the data cache capacity effectively changed.
Reducing the page share slightly increased skew transfer
966,656→983,040→999,424 B; cyclic stayed at 1,884,160 B.
Timing was noisy, including the first and last cells.

**This was not a valid metadata-pressure comparison.** Keep the
receipt as a fixture control, not evidence for a joint policy.
Follow up with many genuinely distinct indexed pack stubs and
count actual index loads, resident wire charges and data GETs.
