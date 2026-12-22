# DF84: exact residual program presizing

Accepted independent engine improvement against exact DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e. This resolves the remaining xdResidProgram encode-side sizing direction from DF84; previous independent units already addressed xdDemote and coded-segment sizing. The selected residual reach decisions already establish the exact three-stream operation counts. Count the varint header, literals, and residual bytes once, then write the same streams into disjoint slices of one final buffer. The existing fallback framing remains if a future operation changes the counts. Decoder, program selection, digest, and framing are unchanged.

| Real or controlled native frame cohort | Allocated before | Allocated after | Exact frames with residuals |
|---|---:|---:|---:|
| Residual-rich 256 KiB control | 7,565,056 B | 2,942,736 B | 4/4 |
| Historical ZeroS3 5.57 MB Go source | 1,976,264 B | 1,191,032 B | 21/38 |
| DF135 5.83 MB Go source | 9,872,112 B | 5,485,952 B | 35/45 |
| Genuine 1.74 MB Go 1.27 executable type-section pair | 72,848,040 B | 47,778,056 B | 27/27 |

The fixture uses actual matched operations, actual residual program construction and an independently copied owner oracle, on two real Go source histories and real native executable type sections of historical source releases. All chosen complete native XD envelopes have identical lengths, ordered base references, SHA-256 and reconstructed bytes. Allocations fall 34–61%; measured elapsed medians improve on three of four lanes, but runs overlapped other qualification and no universal wall-time claim is made.

Seven existing and new native focus checks each ordinary and actual ZEROS3_G1_RETIRE_ALL=1 pass, including native residual lifecycle, exact roundtrip, never-larger, residual COPY bound, DF127 residual application and DF42 serving frame check. Producer identity was regenerated independently, checked after rebuild using the unaltered DF45 identity oracle extracted from its test file; the Code-only patch and derived metadata are separate to keep future merging clean. The pre-rebuild check correctly rejected the stale embedded source; an initial standalone oracle build had unused imports, both retained as raw harness receipts. Independent patch then derived patch replay byte-for-byte to the final source.

Code-only engine blob 521a8bd49dfe760f8a8be2140c63f6387fb28624; regenerated engine blob 4c99366e0d8fd04ac8b62411e07ebba7cd9ce6b3. Code patch SHA-256 c2d5e9f98d062409681a830c92d7a0d896cc11f540dbcbcbe4c915f22e6408ee.

Reproduce on the pinned owner and Go1.27.0: apply changes.patch, optionally producer-derived.patch (regenerate source identity when applying to another revision); copy the test and run TestBacklogResid76 with ZEROS3_RESID76_ROOT pointing to the immutable source and executable fixture tree from 047 and 071. Focused and identity receipts preserved. No cumulative patch touched.
