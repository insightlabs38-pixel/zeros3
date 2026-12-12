# MA2079: repeated-frame locality under accurate charges

Reuse the exact synthetic MA2077 512-frame pressure envelope. Validate
compact compiled operations against the native decoded operations,
then model identical FIFO/minimum and soft 8 MiB policy. This is a
frame-reference trace, not a throughput measurement.

| Trace | Old estimated charge: hits / backing | Actual charge: hits / backing | Compact local: hits / backing |
|---|---:|---:|---:|
| Forward 512 | 0 / 24.63 MB | 0 / 8.37 MB | 0 / 8.37 MB |
| Forward then reverse 1,024 | 512 / 24.63 MB | 174 / 8.37 MB | 254 / 8.37 MB |
| 64-frame stripes ×3, 1,536 | 1,024 / 24.63 MB | 1,024 / 8.37 MB | 1,024 / 8.37 MB |

The extra ejections are harmless for the striped repeat workload (same
hits) but cost re-decodes for the wide reverse sweep. Compact programs
recover 80 hits in that sweep at the same nominal budget; this is
not a recommendation until execution/compilation cost is measured
(MA2081). No change to shared or local cache policies here.
