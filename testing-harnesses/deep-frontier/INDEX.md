# ZeroS3 Deep Frontier

| Batch | State | Current evidence |
| --- | --- | --- |
| [DF0](DF0/README.md) | RESEARCH | Complete. Frozen confirmation, full native cost and safety evidence, and a measured replay bottleneck.  |
| [DF1](DF1/README.md) | INTEGRATED | Complete. Independently measured compute changes and qualified signed replay at fixed physical allocation. |
| [DF2-SATURATION](DF2-SATURATION/README.md) | RESEARCH | Complete. CPU saturation isolated and shared replay confirmed on frozen nginx. Compression-efficiency DF2 remains separate. |
| [DF2](DF2/README.md) | INTEGRATED | Complete. Opt-in relative replay, native retained-history costs, and verified independent confirmation. |
| [DF3](DF3/README.md) | INTEGRATED | Complete. Native mixed candidate generation, opt-in pack planning, and independent retention and access evidence. |
| [DF4](DF4/README.md) | INTEGRATED | Complete. Bounded opt-in verified replay and range reuse, independently confirmed QoS, and measured offline transition costs. |
| [DF5](DF5/README.md) | INTEGRATED | Complete. Opt-in exact scoped repair, operation-local dependency discovery, and verified physical closure recovery. |
| [DF6](DF6/README.md) | NEGATIVE-WITH-EVIDENCE | Callable exact window projection, with no storage or access advantage over the strongest native controls. |
| [DF7](DF7/README.md) | INTEGRATED | Qualified opt-in numeric basis publication and closure, with independent BF16 and optimizer-state evidence. |
| [DF8](DF8/README.md) | INTEGRATED | Opt-in detached DEFLATE decision cells with independently replicated retention and signed-read results. |
| [DF9](DF9/README.md) | NEGATIVE-WITH-EVIDENCE | Fixed-catalog global page accounting exposed carried-basis costs without full-history allocation gains. |
| [DF10](DF10/README.md) | INTEGRATED | Format-preserving opt-in archive replay, independently verified CPU and signed-access gains. |
| [DF11](DF11/README.md) | INTEGRATED | Opt-in exact dynamic headers and work-priced archive predictors, independently confirmed. |
| [DF12](DF12/README.md) | NEGATIVE-WITH-EVIDENCE | Native storage controls beat the hierarchical catalogs. Exact concat subtree seeking qualified as an opt-in reader. |
| [DF13](DF13/README.md) | NEGATIVE-WITH-EVIDENCE | Small authentic discovery gap, specialized contextual retrieval, and verified retention economics. |
| [DF14](DF14/README.md) | INTEGRATED | Opt-in ordinal locator with bounded external construction and independent native evidence. |
| [DF15](DF15/README.md) | NEGATIVE-WITH-EVIDENCE | Exact segmentation oracle and delta-frame granularity; native delta stayed smaller and program frames failed frozen confirmation. |
| [DF16](DF16/README.md) | INTEGRATED | Opt-in base-primed delta frames (XD v2). Primary configuration failed the frozen storage rule; the alt-framing configuration passed all four. |
| [DF17](DF17/README.md) | INTEGRATED | Opt-in survivor horizon prices post-prune retention; exact read-cost memo. Frozen rules passed; pricing beats forbidding survivor deltas at store level. |
| [DF18](DF18/README.md) | RESEARCH | Native locator limited by resident memory and merge peaks (8.3 GB at 34M); 5 B/record fingerprint-run prototype stays exact, opens 18× faster, runs under 1 GiB. |
| [DF19](DF19/README.md) | INTEGRATED | Exact in-memory inflate is the default read decoder: held-out DEFLATE-packed store 1.59× throughput, 0.58× p99; delta store 1.15×, 0.87×. Yield and larger chunk caches stay measured operating points. |
| [DF20](DF20/README.md) | INTEGRATED | Opt-in benefit-screened placement cuts lifecycle writes 1.60× → 1.10× of ingest with 25–30% smaller stores (held-out 0.85× writes). Online-compaction shard fix; exact multipart digest reuse (held-out CPU 0.92×). Settle policy failed its storage rule. |
| [DF21](DF21/README.md) | INTEGRATED | Fingerprint runs are the native locator beyond 1 Mi records: 2.5 B/record resident, 0.46 s cold open at 34M (native 9.7 s), ingest peak heap 0.70 GB (8.3 GB). Incremental placement is the default (held-out 0.85× writes, 0.75× allocation). Six baseline failures repaired; first clean full suite. Consolidation opt-in. |
| [DF22](DF22/README.md) | EFFECTIVE | Cold pack bodies offload to an S3-compatible bucket behind local index stubs: open makes 0 remote requests (naive 800 at 400 packs); held-out 1 MiB reads p99 214 vs 382 ms at 50 ms RTT; cohort bundles 64 → 28 objects at 1.000× dead bytes. Native batches are the recursive replication default (12–120× faster than per-object at 20–50 ms). Local S3-compatible endpoint and simulated WAN only; real cloud NOT RUN. |
| [DF23](DF23/README.md) | EFFECTIVE | Cold packs hold restartable LZRC records (native LZ77 + adaptive range coding, 64 KiB blocks, warm-model pack dictionary): confirm set 12.9% smaller than DEFLATE-6, held-out remote bytes −15.5%. Authenticated read index in stubs: cold 4 KiB overfetch 45.4× → 5.8×. Rebalance recodes cold moves and offloads; persistent disk page cache (warm restart 0 GETs); bandwidth-aware read-ahead. LZRC decodes 30–90 MB/s. Local endpoint and simulated WAN only; real cloud NOT RUN. |
| [DF24](DF24/README.md) | EFFECTIVE | Content-addressed plan cache: fingerprints, shortlists, estimates, per-base-list delta options, kept layouts, closure read costs and settled partitions are reused across passes. Plans and packs identical every epoch; optimize CPU 0.21x (dev) / 0.39x (held-out); one-version change costs constant fresh analysis from 13 to 193 contents. Price: disposable plan-cache/ (38 MB on the 171 MiB dev lifecycle) and net write amp 1.10 -> 1.34. WorkBudget slices for DF27. |
| [DF25](DF25/README.md) | EFFECTIVE | Residual copies (XD v3, `xd3`), default: bsdiff-style approximate copies chosen per frame only where smaller. Cold stores −22.1% on Go ELF, holdout caniuse JSON −7.1%/−2.2%, sed tar −2.4 to −2.7%, busybox −1.9% (archive); others unchanged. CPU 1.03–1.36×, signed reads unchanged. Canonical/deep streams (.tgz −42 to −46%) stay opt-in: ~200× optimize CPU, not memoized. |
| [DF26](DF26/README.md) | EFFECTIVE | Disk-full and memory admission: journal ENOSPC no longer poisons until restart; free-space floor refuses PUT/UploadPart before the body (507, 0 bytes sent with 100-continue), keeping room for DELETE/GC; maintenance defers rewrites near full (churn control: 3/8 runs stuck, candidate 0/16 failures); caches yield and recall refuses near the floor; bounded concurrent uploads (503 SlowDown) cut 96-way PUT peak RSS ~4×. tmpfs ENOSPC only; power loss, real media and recovery cost at scale NOT RUN. |
| [DF27](DF27/README.md) | SCHEDULER_EFFECTIVE | `serve -maintenance optimize`: native bounded scheduler (dirty families, settle 10m / max delay 1h, 256 MiB slices, duty gap, space gate, restart reconstruction, status) runs representation optimization online, safe under signed churn. Bounded mean store 0.57×/0.52× deferred, no starvation (quiet-only waited 9 epochs); CPU ≈ eager (0.97×, frozen rule failed) after DF24 caching; held-out final 1.15× (failed). p99 during 1.91× before; 32 MiB slices + duty 1.33×. Planner depth fix; audit F8-001/F7-002/F8-003 fixed. |

The Grand Frontier baseline is `f02fa499fc88f273ce2455e41712cc484afe86c0`.

The [campaign review](CAMPAIGN.md) consolidates the verified DF0–DF7 results.
