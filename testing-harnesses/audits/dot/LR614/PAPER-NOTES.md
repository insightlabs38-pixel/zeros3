# LR614: Preserve exact bottom-k while exposing work across chains

[SimdMinimizers (SEA 2025)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.20/LIPIcs.SEA.2025.20.html),
§§3–4, puts independent contiguous runs in separate execution lanes
and assigns each boundary window to one run. The transferable result
is a locality-preserving decomposition; it does not require the paper's
different rolling hash or window minimum. ZeroS3's test uses scalar Go
with independent recurrences, not SIMD instructions or a new dependency.

[ParaSync (FAST ’26)](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf),
§4/Figure 8, separates parallel candidate detection from deterministic
boundary finalization. ZeroS3's bottom-k operation has no advancing
cutpoint state: each eligible window's 64-bit value can be visited in a
different order while still retaining the same smallest distinct values.
Overlap matters for exact enumeration, not for merging chunks.

[VectorCDC (FAST ’25)](https://www.usenix.org/system/files/fast25-udayashankar.pdf)
and the [WideCDC FAST ’27 prepublication](https://www.usenix.org/conference/fast27/presentation/udayashankar)
explore throughput by changing or accelerating the boundary-detection
algorithm. That is a different problem. Our control must keep the
full SHA-256 evidence, the exact similarity sketch and every accepted
partial read behavior, not merely comparable deduplication.

For a full bottom-k set, values at or above its maximum can be ignored
without starting a search. The sketch order is independent of visit
order on distinct values. The last lane still returns the exact hash
for the final complete window, so the next block's carry is unchanged.
Test against DF79 stock and the prior MA47 contiguous-only patch; report
CPU and exact output separately for small, authentic and repetitive
inputs. A real similarity-generation holdout is required for claims
beyond this reader path.
