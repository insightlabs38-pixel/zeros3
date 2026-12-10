# MA1041 / LR401: bounded window scanner locality, holdout

Use the MA1038 scanner as the baseline. Exact tables, accepted positions and digest on every mode; bytes from scanner overlap checked separately.

- Taking 256 KiB reader chunks instead of 1 MiB reduced file-backed allocated bytes from 24.7→18.8 MB Git, 19.3→11.2 MB libarchive and 24.7→18.7 MB unrelated. Returned byte deltas were just +2,145 B, +765 B and +2,880 B respectively in the direct-file controls. Timing mixed within the unchanged lanes.
- Touching 16 or 64 future home addresses did not outpace both A/A arms consistently. Two MiB chunks needed substantially more allocation and no repeatable speed benefit. Do not promote pre-touch or wider work units.
- A smaller reader chunk is a credible further allocation tradeoff, not yet a default. Check actual packed-source ReadAt counts, page-cache reuses and verified reads from the optimizer, because more ReaderAt calls can be expensive despite trivial returned-byte overlap.
- LR401: EDBT CAMEL's address-preparation idea transfers mechanically without changing placement, but its measured benefit did not transfer reliably to the bounded Go insertion on these three shapes. The confirmed result is work-unit sizing, not speculative prefetch.
