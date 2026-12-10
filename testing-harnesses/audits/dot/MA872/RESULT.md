# MA872: whole SST slowdown did not reproduce with streaming verification
Retest the 4 MA867 decoder arms without allocating an aggregate output slice. The same whole native route streams into SHA-256 and verifies the exact original digest and wire length; no range dispatch. Three fixtures × 9 interleaved rounds × 4 arms × 2 GC settings yielded 216 timed exact stream receipts. Only the first 72%-GC lane resembles engine defaults here; disabled auto-GC is a diagnostic with a forced GC before each arm and no measured in-arm collection.

| Whole typed-only | CPU / B at GC=72 | CPU / B at GC disabled |
|---|---:|---:|
| wide raw | .970 / .946 | .951 / .945 |
| wide Snappy | .948 / .961 | .968 / .961 |
| narrow LZ4HC | .890 / .987 | .982 / .987 |

Default-like wide pairs favored typed reuse in 8/9 raw and 7/9 Snappy; disabled GC in 7/9 and 5/9 respectively. The difference was a few percent, not the apparent ~20% penalty in the original in-memory collector. The comparison does not isolate GC as the cause of that prior result; both verification work and allocation shape changed. Offset-only was mixed and yielded no meaningful allocation change. Whole typed reuse is plausible but modest; do not enlarge the qualified MA866 patch or assume the dramatic range win applies. Real native range and hard-codec behavior remain separately qualified.
