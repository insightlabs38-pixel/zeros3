# LR201: Keep canonical snapshot bytes, bound serializer scratch

[Spice, OSDI 2026](https://www.usenix.org/conference/osdi26/presentation/holmes) makes metadata reconstruction bulk rather than fine-grained and separates physical image layout from the restore interface. [RASK, FAST 2026](https://www.usenix.org/conference/fast26/presentation/zhao) likewise finds that higher-level ranges can cut index costs, while fragmentation defeats an overly broad range strategy. [Z-LFS, ATC 2025](https://www.usenix.org/system/files/atc25-hwang.pdf) separates immutable segment metadata from short delta records (§4.4), with distinct commit/recovery responsibilities. ZeroS3 already separates the changed-key list from the canonical portable descriptor. The inferred opportunity is bounded row windows during canonical re-encoding, not a new disk format, a recovery protocol, a hash shortcut, or an attempt to transfer reported system speedups.

The primary experiment extracts the real DF48 snapshot types, encoder and constants. It uses the same Go JSON implementation to encode small contiguous slices of rows, assembling the identical envelope and CRC. Across plain, heavily escaped and long-name fixtures at 32,768 and 131,072 rows, every output was byte-identical. Three interleaved cold-allocation samples per cell include encoding and output assembly. Empty nil/empty nonnil arrays and an invalid timestamp keep the reference result.

| 131,072 rows | Frame MB | Stock ms / alloc MB | 1,024-window ms / MB | 1,024 window, 10% low capacity hint |
|---|---:|---:|---:|---:|
| Plain | 29.36 | 226.79 / 190.11 | 51.65 / 30.56 | 74.73 / 60.66 |
| Escaped | 35.00 | 252.87 / 236.11 | 61.12 / 36.20 | 69.39 / 72.07 |
| Long-tail names | 30.89 | 198.24 / 191.63 | 54.99 / 32.09 | 61.48 / 63.76 |

The near-exact hint is a controlled best-case upper bound; it is not obtained by serializing the target in production. Undershoot demonstrates the extra frame growth, and the small escaped fixture went 33.57→36.66 ms when 10% underhinted even though allocation still fell. The final run uses the actual magic extracted from the source; the earlier fixture's internally matched but non-native magic is retained separately and is not evidence. Cumulative allocation is not peak heap or RSS.

Next native gate: compare a sparse edit's actual verified base-frame length as the hint, include cold and warm encoding pools, changed-width content, whole import/verification still checking target digest and footer, and retain the ordinary path for small/replaced snapshots. A candidate must handle Go encoder calls defensively and never weaken the portable equality contract.

Reproduce: generate snapshot_test.go with python3 code/extract.py PATH/zeros3.go, then go test -v snapshot_test.go code/window_test.go from one directory. Checked-in extraction is in code/snapshot_test.go.
