# LR193: Remote index retention and decoded-table reuse

The cache counts only the serialized ZSRI bytes, but also retains an amd64 40-byte slice-bearing descriptor per row. On the SHA-verified MA218 cold stub, 161,337 charged bytes describe 383 rows (109 raw, 273 restartable, one dictionary): at least 176,657 bytes retained. This excludes map buckets, allocator rounding, paths and the single oversize item the current LRU deliberately allows. There is no measured process RSS claim.

A 512-key footprint simulation repeated this exact native geometry under a 32 MiB LRU budget. Wire-only accounting peaked at 36.57 MB (207 retained indexes); full eager accounting peaked at 33.39 MB (189), but lost 3.35 percentage points of uniform hit rate and about 2.1 points under fixed or drifting skew. An eight-byte per-row offset array referencing the immutable wire rows projects 33.54 MB (204), within 0.51 points of wire-only across all three streams. These are equal-size independent keys and synthetic accesses, not observed production popularity or network behavior.

Eagerly memoizing the three native parsed block arrays would add at least 21,252 bytes per copy before slice and memo overhead. A 16-entry per-index memo hits 5.9% under uniform and about 45% under skew or drift. Testing the direct validated wire view first is preferable: no new cache, key lifetime or admission assumptions. MA354 evaluates that path separately. MA355 should compare point probes and actual read-index misses before changing accounting.

Primary reading:
- [CloudTS, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-kai.pdf): independent metadata, dictionary and bitmap geometry. Here full block digests are not dictionary candidates; the duplicate representations are the row descriptors.
- [3L-Cache, FAST 2025](https://www.usenix.org/system/files/fast25-zhou-wenbin.pdf): report lookup overhead independently from miss rate rather than importing learning machinery for small parsed indexes.
- [S3-FIFO, SOSP 2023](https://www.cs.cmu.edu/~rvinayak/papers/s3-fifo-sosp-2023-fifo-queues-are-all-you-need-for-cache-eviction.pdf): one-hit admission and queue metadata overhead motivate a low-overhead later comparison, not an eviction policy switch based on this trace.
- [Segcache, NSDI 2021](https://www.usenix.org/conference/nsdi21/presentation/yang-juncheng): co-locate metadata and elide per-object representations; keep exact keys here rather than adopting a lossy consumer.

Run python3 code/model.py /path/to/MA218-generated-cold.remote. The script reads only the sidecar's index length and SHA, checks structure and uses fixed workload seeds; it never reads the remote endpoint.
