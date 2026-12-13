# MA2766: reuse bounded group verification read storage

All 54 native diagnostic arms matched exact group digests and
reports. Both real object stores additionally ran whole shallow
and deep verification. The default-target 56K-record control
exercises only the group verifier, not a whole valid object store.

| Fixture | Group verification allocation: stock → reuse | Whole verify allocation ratio |
|---|---:|---:|
| Libarchive | 1.56→1.13 MB | 0.993× |
| Actual short pins | 7.63→5.36 MB | 0.974× |
| 56K short records / default group target | 320.0→246.6 MB | Not measured |

Allocation fell in all six pairs per lane. Fixed-size direct reads
alone saved 14–24% within the group checker; per-scan reuse saved
23–30%. Elapsed and CPU were mixed in the smaller cases, and the
end-to-end allocation win was modest. Keep the repro code, not a
default patch yet. A default-size history of repeated *valid*
authority records can test real whole-store materiality without
needing tens of thousands of distinct object writes.
