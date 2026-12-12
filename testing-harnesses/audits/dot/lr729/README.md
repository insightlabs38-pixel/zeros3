# LR729: make exact window-anchor retention cheaper

Question: MA2389's envelope quotas did not improve index reuse. Can DF84 keep more anchor indexes for the same cap, without changing which COPYs are selected? Three recent primary papers separate construction, lookup locality, and space overhead.

- [Tang et al., *Succinct and Fast Tiny Pointer Hash Tables*, PVLDB 2026](https://www.vldb.org/pvldb/vol19/p2168-tang.pdf), §§3–5, 8: compact references and quotienting reduce storage; the flattened form trades some slack for locality. The external reference table, overflow, cuckoo movement of fingerprints, and resizing solve problems not present in our immutable readers. The transferable idea is to encode only the fields the next stage needs. MA2393 tests this in the transient merge stream; it does **not** claim a new persistent index.
- [Groot Koerkamp et al., *Non-Minimal k-Perfect Hashing*, ESA 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol388-esa2026/html/LIPIcs.ESA.2026.20/LIPIcs.ESA.2026.20.html), §§5–6: bucket placement gives an interesting static lookup locality tradeoff, evaluated for separate mixes and cache sizes. A replacement k-PHF is not a like-for-like change here: ZeroS3's encounter order and bounded probing intentionally determine which repeated anchor positions survive. First benchmark exact resident packing (MA2394) with unchanged probe sequences.
- [Attiya, Oshman & Schiller, *Space-Efficient Lock-Free Linear-Probing Hash Table*, DISC 2026](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.DISC.2026.26): supports live updates, deletion and lock-free reclamation with small extra metadata. ZeroS3 inserts in deterministic order before publication and does not mutate a published anchor table. Concurrent insertion or deletion would be gratuitous and could change results.

A subsequent exact variant can snapshot occupied slots into a bitmap, a rank base per 64 slots, and a dense vector of original entries; readers find the original slot via bit and popcount, with probing and comparisons unchanged. An empty probe reads no dense entry. This adds dependent operations to occupied probes; it also needs temporary stock and compact arrays unless the constructor is reworked. Treat the following as an array-footprint model, not as a CPU, heap-peak or budget result. Before a production candidate, measure actual occupancy, miss mixes, tight-pool read amplification and build peak independently. No change to storage format, probe bound or retained-anchor policy is proposed.

## Observed occupancy after MA2393

These are exact stock table sizes and occupied counts from the pilot. The rank column uses the model above and reports only steady array bytes.

| Fixture | Occupied / allocated slots | Estimated rank bytes vs stock |
|---|---:|---:|
| generated | 262,170 / 524,288 | 52.3% |
| nginx | 159,859 / 262,144 | 63.3% |
| wide-fallback | 1,048,230 / 2,097,152 | 52.3% |
| zstd | 152,356 / 262,144 | 60.5% |

Every observed occupancy was below the nominal two-thirds. A dense vector would be materially smaller but cannot count a scratch array clipped in place as memory freed: Go still retains its original backing allocation. Sampled process pressure and positive-query costs must justify a second retained representation. MA2397 is the lower-risk transient path and does not implement rank compression.
