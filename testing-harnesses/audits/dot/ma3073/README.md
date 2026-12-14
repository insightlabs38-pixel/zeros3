# MA3073 · Real namespace pages under scan admission

All 80,568 returned page instances matched byte-for-byte against
independent checksums of native DF94-written, synced ext4 pages. The
release-tree filenames were real; row payloads were synthetic. Every
cache miss still used the normal page CRC and structural validation.
These are logical file-read counts, not device latency or throughput.

At 4 MiB, unconditional head-only admission reread about 5.0× the
logical bytes when the repeated sweep fit. The size-guarded arm retained
stock in those lanes and matched its counts. Under repeated oversize,
the guard cut foreground misses 206→32 and total bytes by 10.5% on
both corpora; rotated oversize saved about 85% of foreground misses
but total bytes moved less than 2% in either direction. At 1 MiB key
hot spots mostly still churned even after skipping sweep admission.

Hold a broad policy. The 1 MiB observation pointed to shard placement:
the actual current hash sends the first 16 adjacent pages of this
generation to just four shards. MA3078 isolates that effect with
admission unchanged.
