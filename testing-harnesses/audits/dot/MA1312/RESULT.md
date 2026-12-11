# MA1312: qualified streaming prune alternative

Standalone against DF69/70 engine Git blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, or add-on to matching
[MA1308](../MA1308/RESULT.md). Both reconstruct engine SHA-256
`8847ceab862c5c015ee0e677509892806e21c462fe5d755303e4ab2587ed3825`
at zero fuzz, with unchanged producer keys. Use one form.

The frame collector is still available; durable apply consumes the
same typed encoder one frame at a time. It performs the format
transition after the first encoding but before the first frame parse
and append, keeping the original per-frame hooks and sync unit.
The wire schema and retained roots do not change.

Thirty copied-checkpoint apply cells had identical complete reports,
grown journal SHA and reopened survivors. Wall medians were 5.30 →
6.33 ms on the wide two-frame case, 5.11 → 5.08 ms on dense two-frame,
and 27.13 → 30.78 ms in the narrow-control case. Do not claim a
general apply speedup. [MA1311](../MA1311/RESULT.md) isolates the
encoded staging-memory benefit.

Six focused normal and six race groups passed, both Linux builds, and
eight existing explicit prune crash boundaries in normal and race
modes. Keep this available as a memory alternative; do not introduce
it as a universal throughput default. A separate real production-size
panel measures large apply and boundary heap.
