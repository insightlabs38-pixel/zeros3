# MA4630: real ext4 bounded replacement overlap

For the MA4616 16-pack survivor geometry, write and sync scratch
replacement files, verify the persisted native index and each retained
record, then release the disposable old batch. Full normal and race
observations matched. Counts are regular-file blocks in the selected
replacement set, excluding idle controls and filesystem metadata.
This is not a live-store transaction or device-write measurement.

| Case | Source packs per transaction | Extra peak | Final blocks | Final pack files |
|---|---:|---:|---:|---:|
| 256 scattered | 16 | 98,304 B | 98,304 B | 4 |
| 256 scattered | 4 | 24,576 B | 98,304 B | 4 |
| 256 scattered | 2 | 12,288 B | 98,304 B | 8 |
| 16 scattered | 16 | 8,192 B | 8,192 B | 1 |
| 16 scattered | 8 | 4,096 B | 8,192 B | 2 |

For 256 scattered survivors, four at a time also writes exactly the
same logical 97,344 bytes as the global rewrite. Two at a time writes
97,664 bytes. For 256 clustered, no-op dominates all rewrites because
the live records already fill the four retained packs. The smaller
copy-before-release peak matters only when retirement is independently
safe; no release or packing policy changes here.

Run `python3 summarize.py` with the published exact phase receipts
to verify normal/race rows and regenerate the observed Pareto set.
