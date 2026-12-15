# MA3694: exact small STORED ZIP clipping

Each native lane checked a genuine ZeroS3 ZIP representation
with a 24.67 MB STORED entry, its small-entry control, and an
explicit short-read/no-output oracle. The new cap applies only
when the final selected segment is STORED. Its byte offset
maps exactly to a canonical plaintext offset.

| 4 KiB range | stock reader demand | bounded demand | stock → bounded allocation |
|---|---:|---:|---:|
| starts 64 B before STORED | 16,777,216 B | 4,532 B | 16,848,096 → 75,744 B |
| middle of STORED entry | 12,335,301 B | 4,096 B | 12,341,400 → 8,344 B |

Five ordinary interleavings, both faster than both stocks in
all five; middle 2.19–2.47 ms → 0.019 ms, edge 3.13–3.26 ms
→ 0.034 ms. All bytes exact with ordinary/race. Demand is
the number of bytes read through the canonical reader
interface, not measured physical reads or wire traffic.

Whole, existing large clip and trailing control retained
identical canonical demand. Whole timing did not improve.
MA3706 independently qualifies the narrow clean patch.
