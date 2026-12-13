# MA2822: raw-only borrowing from the existing verify read buffer

The experiment borrows the payload from the reader only in a full scan
without either callback. It keeps the same index, record-header, SHA-256
and body verification, then drops the borrowed bytes before the next
read. No shorter proof or additional stored state. Both file formats,
96 native runs and 768 full scans matched exact input IDs and validated
row arrays.

| Lane | V1 CPU / allocated bytes | V2 CPU / allocated bytes |
|---|---:|---:|
| Raw, 1,024 small records | 0.738× / 0.533× | 0.745× / 0.503× |
| Raw, 65,536 small records | 0.998× / 0.955× | 0.954× / 0.955× |
| 8,192 truly compressed | 0.976× / 0.999× | 1.010× / 0.999× |
| Raw, late 256 KiB record | 1.141× / 0.798× | 0.940× / 0.798× |

Small-raw CPU improved in all 12 pairs. The wide V1 counterexample
rules out blanket borrowing; [MA2825](../ma2825/PLAN.md) tests an exact
file-size and all-raw guard with a separate 4 KiB holdout. Existing read
callbacks and salvage remain unchanged. No default or throughput claim.
[Evidence](raw/summary.json).
