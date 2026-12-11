# MA1320: avoid decoding generated JSON before the live prune commit

The existing journal still receives its exact JSON bytes and uses
the original decoder on replay. Live apply reuses already-built
structured values after validation; legacy name normalization
goes through the old wire parser instead. No trust is granted to
readback, external data, or invalid version ID forms.

All 24 durable store copies wrote identical full journals and
reopened with exact survivors and current values. Four alternating
timing pairs per workload exclude separate first-frame calibrations.

| Case | Median apply alloc | Median apply time |
|---|---:|---:|
| 34,560 IDs / six production-size frames | 38.04 → 30.94 MB | 41.08 → 32.66 ms |
| 11,520 IDs / three production-size frames | 19.23 → 16.16 MB | 22.16 → 19.71 ms |

Both allocation and wall time favored the trial in all four pairs
for each lane. First-frame heap fell ~356 KB and ~282 KB, respectively.
The original run passed both durable lanes but failed a separate
edge fixture that had incorrectly expected compact uppercase UUIDs
to be valid. The corrected fixture preserves that spelling as a
rejection control, compares normalized legacy names and accepted
UTF-8, and is run separately without redoing the durable samples.
