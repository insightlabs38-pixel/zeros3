# MA2840: validated raw40 rows into native locator records

This removes MA2839's intermediate entry slice, which the actual
inventory scanner already avoids. Use the stock scanner and a
structurally equivalent audit-only raw40 scanner, both writing
preallocated native locator rows. The real on-disk packIndexWorker
output was the preflight oracle for both. CRC-32C, contiguous offsets,
checked lengths and duplicate SHA checks stayed in both arms. The lab
footer is intentionally not a valid ZeroS3 format.

| Pack rows | Direct scan CPU | Scan + locator build CPU |
|---|---:|---:|
| 4,096 | 0.709× | 1.000× |
| 210,434 | 0.810× | 0.908× |

The direct scan was faster in all 12 pairs. Adding the native locator
builder preserved a 9.2% large-pack CPU improvement (five of six),
but not a small-pack CPU improvement. Allocations stayed essentially
unchanged. This is a memory-buffer scanner result, not actual open,
file latency, or served GET. [MA2841](../ma2841/PLAN.md) checks
transfer to warm file reads. [Summary](raw/summary.json).
