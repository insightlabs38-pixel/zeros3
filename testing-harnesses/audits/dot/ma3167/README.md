# MA3167 · Libarchive whole-repair holdout did not reproduce the CPU gain

Six balanced stock/bare-file/same-code permutations restored, reopened
and verified all 18 real 20,982,480-byte packs built from the independently
verified libarchive release. Identical pack bytes and full proof each time.

- Candidate median CPU: 1.058× stock, 1.089× the same-code lane; only
  two of six pairs faster against either. The same-path median was 1.079×.
- Candidate median wall: 1.069× stock; no reliable elapsed-time win.
- Allocation fell 2.2% versus stock (all six pairs), without an RSS
  claim. One candidate trial used 503 ms CPU versus 45–51 ms controls;
  the CPU median of the other five still exceeds stock.

Hold the bare-file copy optimization. The isolated [LR865 copy test](../lr865/README.md)
and [MA3164 curl trial](../ma3164/README.md) do not transfer to this full
repair. Keep the independent [healthy-retry staging patch](../ma3160/README.md);
it avoids the write for a different cause without relying on copy speed.
