# MA1018 draft: portable exact target-filtered bit-patch index

Proceed only after MA1014 independently prices the large, dense and small cases. Draft uses selected two-probe filter, unchanged default source stride/alignment, and stock fallback for either side below the measured 128 KiB control. No source-order, seed key, match policy or wire-format change. Every actual index query is a byte-aligned source-independent target word that was inserted into the gate; false positives only keep additional source rows. The exact first/latest source map remains authoritative.

Compare baseline map values at each candidate target key, exact full record/programs and native restores on separate archive families. Confirm the fallback on the small group; race, producer identity, descriptor and both Linux builds. Do not run or recommend this draft if the holdout misses.
