# MA3938: real metadata archive verification, reads vs allocation

Stock, scratch reuse, first-pass 32 KiB buffering, and both ran on
actual ext4 checkpoint archives. All four kept the exact root and
full authoritative comparison, both digest passes, and identical
frame bytes. Ordinary/race also passed inherited metadata and
portable snapshot checks. Seven paired warm rotations, not device
read latency.

| Archive | Arm | First scan ReadAt | Alloc bytes | Median ms |
|---|---|---:|---:|---:|
| 80 objects / 3 pages | Stock | 6 | 112,784 | 0.078 |
| | Scratch | 6 | 106,704 | 0.072 |
| | Buffered | 1 | 145,696 | 0.104 |
| | Both | 1 | 139,616 | 0.099 |
| 1,536 objects / 25 pages | Stock | 50 | 1,038,696 | 1.112 |
| | Scratch | 50 | 908,776 | 0.817 |
| | Buffered | 4 | 1,071,608 | 0.984 |
| | Both | 4 | 941,688 | 0.927 |

Scratch saved 129,920 B and 25 allocations on the 25-page archive,
and elapsed won 5/7 there, 4/7 at 3 pages. Buffer-only lost elapsed
5/7 on each despite fewer read calls; leave it out. MA3952 qualifies
scratch only. No avoided hashed bytes, physical IOPS, end-to-end
production claim, or argument for combining the patches yet.
