# LR101: Multipart part-number selection without sorting every remaining part

A part number is a unique integer in 1..10,000. The normal page iterates a
map and sorts all matching numbers under the store lock. The candidates
keep exactly the same pointer snapshot and markers: scratch bitmap under
lock, that bitmap plus a bounded 128-position direct probe for dense narrow
pages, and sorting immutable pointer snapshots outside the lock.

| Durable/replayed fixture | Bitmap time | Probe + bitmap time | Baseline → bitmap allocation per call |
|---|---:|---:|---:|
| 384 sparse parts, head 16 | 0.201× | 0.240× | 3,200 → 128 B |
| 10,000 dense, head 16 | 0.129× | 0.001× | 82,048 → 128 B |
| 10,000 dense, head 1,000 | 0.142× | 0.167× | 90,112 → 8,192 B |
| 2,400 high-cluster, head 16 | 0.136× | 0.138× | 20,608 → 128 B |
| 18 spread parts, middle 16 | 1.055× | 1.016× | 224 → 80 B |

Each rep processes 12 same-result requests and rotates the four algorithms.
The dense head-16 shortcut is a deliberate best case, not an endpoint-wide
claim. It looks up 17 consecutive present part numbers instead of visiting
and sorting 10,000. Clustered head can miss all 128 probes and still return
through bitmap fallback. Snapshot sorting moved work off the lock, but
used about the baseline allocation and increased single dense head-page
time to 1.673×.

In seven mixed bursts of eight 16-part readers and 48 durable replacements,
P4 median paired elapsed was 0.316× bitmap and 0.007× direct probe + bitmap
in the all-dense fixture. The 95th-percentile reads per burst (192 requests)
were about 5.83 ms baseline, 2.12 ms bitmap, 0.012 ms probe in this fixture.
Read and write overlap varies as the readers finish; this is not a service
tail-SLO claim. No persistent bitmap or extra write path was needed.

**Preserve the bounded hybrid preview**. MA164 should confirm transition
thresholds and the existing signed endpoint, and audit nearby multipart
upload cursor work independently.
