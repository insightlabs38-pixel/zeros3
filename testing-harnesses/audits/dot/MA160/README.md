# MA160: allocate journal-witness scratch only for actual bytes

V4 witnesses used to create at least one 1 MiB buffer even when
the prefix was empty or already wholly covered by verified hashes.
Return the exact existing hashes without a worker if no work is
left. Otherwise grow private worker scratch up to the actual
uncovered span, with the same 1 MiB ceiling and hash block order.
Legacy V2/V3 prefix verification sizes its one scratch separately.
The journal, frame CRC, sealed states, and on-disk format are unchanged.

| Modeled prefix | Baseline allocated | Selected |
|---|---:|---:|
| Empty | 1,049,024 B | 40 B |
| 4 KiB | 1,049,248 B | 4,768 B |
| 512 KiB | 1,049,248 B | 524,960 B |
| Three wholly reused blocks | 1,049,152 B | 136 B |
| Reused blocks, short uncovered suffix | 1,049,360 B | 5,632 B |

Measured same-binary warm SharedOpen, 24 alternating pairs per
fixture: 40 objects allocated 3.95→2.90 MB at 1.028× paired elapsed;
4,200 objects 8.27→7.92 MB at 0.962×. Earlier separate binaries had
mixed timings; the selected result is allocation, not a broad speed
claim. Stronger 64 KiB caps cut memory but raised one long-prefix
case from 17 to 267 reads. Keep those and direct-read controls
independent, preserve the original ceiling in the selected path.
