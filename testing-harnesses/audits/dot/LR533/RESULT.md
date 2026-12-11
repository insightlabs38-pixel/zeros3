# LR533: a higher manifest inline limit delays physical reclamation

Close the lifecycle question raised by [LR532](../LR532/RESULT.md).
Test the same engine and encode-once patch with native transaction
publication, 64/128 KiB inline limits and JSON/compact manifests.
Use separate valid CDC cohorts with 67 distinct chunks per body,
27 live manifests, and 21 archived versions pruned in each cell.
Read six survivors through signed GET after the final reopen in
each cell (24 exact responses). Measure allocated regular-file
bytes using filesystem blocks after each close.

| Format | Inline cap | Live | After prune + GC | After repack |
|---|---:|---:|---:|---:|
| JSON | 64 KiB | 7,405,568 B | 5,296,128 B | 4,861,952 B |
| JSON | 128 KiB | 7,385,088 B | 6,135,808 B | 4,857,856 B |
| Compact | 64 KiB | 5,390,336 B | 4,915,200 B | 4,415,488 B |
| Compact | 128 KiB | 5,382,144 B | 5,398,528 B | 4,411,392 B |

The initial advantage of the higher limit is below 0.3% here.
Under normal expiry plus GC it uses 16% more disk in JSON and
10% more in compact. A separate repack recovers the nearly
identical end state: only one 4 KiB block separates the limits.

This supports the caveat highlighted by [ACOS (FAST 2026), §3.3](https://www.usenix.org/system/files/fast26-baron-updated.pdf):
packing records can replace individual deletion with copying live
contents out of a container. Keep 64 KiB. This is a projection from
one controlled retention workload, not a change to default policy.
