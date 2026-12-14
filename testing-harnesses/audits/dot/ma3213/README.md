# MA3213: Direct binary pin proofs

The point proof kept both authority reads, original piece order and
each physical presence/length check. On verified pin roots only it
bypassed building hex refs and decoding them again. The actual marked
delta was not accepted by this shortcut: the same ten real curl deltas
used the full walker and passed in both ordinary and race runs.

72 exact signed Copy/readbacks and all 72 matched 20-proof timing
samples completed. Allocated bytes fell 19–20% on the 139-piece curl
archive and 30–46% on the three-piece member in both layouts. Median
member elapsed was 0.72–0.74× stock, whereas grouped archive elapsed
was 1.25× despite fewer allocations (including severe outliers);
legacy archive elapsed was 0.82× stock. These are proof times, not
signed request latency. Keep the broad variant experimental. MA3215
separately checks a small cap and exact failure parity.
