# MA91: Exact Parquet physical headers and configured bounds

**EFFECTIVE.** DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, lines 127317–128210. [Qualified same-wire patch](patches/qualified-after-ma90.patch) stacks after MA90. For accepted files, footer metadata, physical PageHeaders, component receipts and served bytes are unchanged.

| Measured lane | Before → after |
|---|---:|
| 8,192-chunk file opened under a 10-chunk cap | 7.20 → 0.20 ms median; 2.77 → 1.21 MB allocated |
| 1,024 columns, scan of physical PageHeaders | 5,611,456 → 1,711,232 B across 16,384 calls |
| Go-derived Snappy, long PageHeaders | 397,824 → 157,216 B; 111 → 46 reads; 0.356× paired time |
| Go-derived mixed long/short PageHeaders | 586,752 → 408,101 B; 231 → 199 reads; 0.718× paired time |
| Wide native file encode | 30.34 → 22.54 MB source bytes; 525.69 → 518.09 MB allocated; 1.021× paired time |

- **Configured ceilings:** a real 3,632-byte statistics header no longer passes a 3,631-byte direct parser cap. The scanner honors the same ceiling before probing/callbacks; an exact-size budget accepts. Count the configured total chunks before constructing an over-budget row group. Healthy acceptance and exact limit-boundary behavior were verified.
- **Fresh probes:** adapt within 96 B–8 KiB after the previous validated header; the initial window and bounds are explicit. Smaller or larger failed initial probes can retry the original request shape once. Every accepted header is still read at its current physical offset, with independently owned public metadata and a private reusable encoder descriptor. The mixed lane reduced calls but required 154.57 vs 143.43 KB cumulative allocations.
- **Do not retain lookahead:** cached bytes from an earlier oversized window reduced some small-page calls, but concealed a deliberate late ReaderAt fault which both the old and qualified fresh probes surfaced. Fixed 128-byte probes alone increased read requests for long statistics.
- **Qualification:** exact metadata and header identities across 26 physical files; three long/mixed files generated from public Go release bytes. 16 complete native input/mode artifacts and 64 exact slices. Twelve unchanged signed responses and unchanged root recipes after reopen/deep verification. Local exact-boundary and short/large probe fallback controls, race, standalone build/vet and zero-fuzz patch application. Five alternating repetitions; counts are read requests/bytes at ReaderAt, not physical-device traffic or remote latency.

[Reproduction](code/run.sh) · [raw trials](raw/timed.txt.gz) · [summary](raw/summary.tsv) · [exact evidence](raw/exact.txt.gz). LR54 follows, then MA92 resumes DF40 line 128211.
