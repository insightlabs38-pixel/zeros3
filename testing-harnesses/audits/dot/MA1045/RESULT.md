# MA1045: packed authority validates the queue and scan tradeoff

Tested the MA1038 bounded scanner with independent 256 KiB chunk and single-queue-window-per-worker modes. Three packed 9–10 MiB histories; 45 identical authorized window-envelope hashes and 405 signed ranges after archive/reopen. Native scan, encode, and local pack counters were all exercised. Keep stock reader granularity and queue defaults.

- 256 KiB scanner actual returned logical bytes changed only ~1.6–1.8 KB, but local pack ReadAt returned bytes rose 10–19% on all three corpora. Full migration allocation improved 2–9% and real Git loopback work was slower. Flat direct-file returned bytes in MA1041 hid pack-boundary I/O.
- Queue-only mode preserved scanner requests. Migration allocation moved within roughly −2%/+3%, and physical bytes were flat on real TARs but higher on the unrelated-initialized edit control, with worker-schedule variation. Good optional memory bound from MA1040, not compelling default migration change.
- Combined mode retained exact bytes but did not undo the physical traffic cost of smaller reads.
