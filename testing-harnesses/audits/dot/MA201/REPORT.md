# MA201 complete: reuse disk-cache miss scratch within the native fill

On an existing sparse disk cache file, each failed slot read used to
allocate a full page before doing the remote fill. Reuse that unsuccessful
buffer inside one sequential set of disk probes. An intact page transfers
its backing to memory cache and clears the scratch immediately; partial
tail pages keep their previous sized allocation. Page width, magic,
CRC, retry/miss classification and persisted layout stay unchanged.
This is copy-free and adds no global pool or retained scratch budget.

**Isolated ext4:** for 32,768 probes and one caller, 10% hits went
242.11→94.86 ms and 576.03→58.37 MiB allocated; 50% hits went
195.50→146.19 ms and 576.13→286.75 MiB. Global pool was competitive on
misses but allocated an extra object on hot hits. At 100% hits the
selected path retained identical allocated bytes and verified payloads.

**Whole native fill of 512 pages and a 399-byte tail:** with 10% disk
hits and four callers, 24.90→16.92 MiB allocated; 50% with one caller
22.07→17.66 MiB and 12.37/11.77→8.56 ms (base/identical control to
candidate). With one caller and over 99% misses, fixed-link control
25.41→16.55 MiB and 7.72/6.31→5.78 ms, at exactly 8 GETs and
8,388,608 transferred bytes. All-hit fixed 5.07/4.12→4.10 ms
and 17.19 MiB unchanged. Adaptive timing and request sizing varied in
some all-miss cells; this is a local allocation result, not a general
transport-throughput claim. Exact data matched after cold fill and
after further scratch reuse. The persistent fixture ran on ext4 and
the ranged response origin was local/in-process.

**Qualification:** native cache restart, eviction, torn/corrupt recovery,
raw/blocked spans and four-way fill passed under race (14.098 s).
Standalone, single-file vet, and exact reapplication to MA200 passed.

Selected source SHA-256: `a589323b7298452b5dababbda0f4afb4a23e2209d04b1cd56eca797514267f60`.
