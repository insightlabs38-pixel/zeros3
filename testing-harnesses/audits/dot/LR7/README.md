# LR7: Retention cohorts before physical reclamation

**PROMISING in bounded native-codec replay. No engine change.** Initial placement by known expiration bands met the frozen gate in all six held-out cells. A larger count of smaller live packs is the main counterweight. Continue with actual store/remote-object bookkeeping and real retention traces before considering a production change.

Pinned source: 133703d6d8a8d7c6c6eccf4218b88877ae15ab36 (Q1). Same exact SHA-256 CDC references, independent stock compression and root expiry schedule under all variants. Frozen policy and method in [FROZEN.md](FROZEN.md); five complete papers, including a FAST 2027 prepublication, are in [SOURCES.md](SOURCES.md).

### Primary: 512 KiB, mixed packs reclaimed at 50% dead

| Family / trace | Arrival → known-expiry rewrite bytes | Change in charged byte-epochs | Change in live pack-epochs |
|---|---:|---:|---:|
| Compiler ELF / stable | 15,477,421 → 716,256 | −18.3% | +61.6% |
| Compiler ELF / shock | 11,690,621 → 1,331,721 | −13.7% | +34.0% |
| Timezone ZIP / stable | 12,759,209 → 370,998 | −15.5% | +116.3% |
| Timezone ZIP / shock | 9,189,737 → 727,709 | −14.8% | +46.7% |
| Raw Parquet / stable | 19,018,570 → 636,679 | −16.9% | +42.4% |
| Raw Parquet / shock | 13,868,826 → 1,238,655 | −12.0% | +24.6% |

- Held-outs: rewrites −88.6% to −97.1%, full-victim modeled reads −87.4% to −97.8%; charged peak including both copies −9.8% to −22.7%; new-root pack fanout −2.7% to −14.5%. Ingress wire length rose less than 0.03%. Higher aggregate pack count is a real possible penalty for opens, locator state, object requests and metadata; wire bytes do not price these. Do not infer I/O elapsed time from counters.
- The completed-lifetime median chose the same held-out packings as policy; it adds no demonstrated value. A sorted perfect-expiry order without hard class boundaries was much less effective. [Follow-ups](FOLLOWUP.md) isolate why and compare against smaller packs/no rewrite.
- Exactness: 192 frozen cells and 40 follow-up cells; all live root memberships checked at all epochs for every cell, 10,183 distinct encodes summed across independently generated input-profile pairs, native decode equality, 96 actual packs written/reopened and byte-length checked (and 96 sampled whole roots restored) per main run. Independent replay retained identical non-timing counters. No real store GC, server, upload, credentialed API, arbitrary delta graph, or production data involved.
- Fixtures are reproducible versions made from authentic file bytes, not authentic retention telemetry. Four declared classes are strong side information; a real service may only know a minimum TTL, or not know one at all. Common batch flush each epoch; no ingest stall measured. Cold restore fanout is a count of packs, not locality, RTT, staged data/checksum traffic or callback time. Native packs use independent stored payloads, not preset dictionary groups. Pack occupancy rounds each file to 4 KiB and omits remote per-object minimum billing, separate manifests, indexes outside the packs, provider retention, and delete grace. Whole-victim reads are a pessimistic effort proxy, not a claim that a real remote repacker reads a whole object.

Reproduce: run [code/run.sh](code/run.sh) with a clone containing the pin, the exact linux/amd64 Go 1.27.0 toolchain, and a scratch directory. The script checks input SHA-256. [Raw receipts](raw/run.log) give bytes, graph checksums, logical I/O counts and pass status; [primary deltas](raw/primary.tsv) regenerate from stdout.
