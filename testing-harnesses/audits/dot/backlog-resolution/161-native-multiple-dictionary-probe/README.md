# 161: Native cold multi-dictionary opening and probe assignment

F17-I001/I002/I011. Owner DF139 8c8941471b643db3f833a6246fb3f0795041c396 and engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. The F17 audit showed older multi-dictionary potential using large pricing matrices. Here compare the much newer actual single dictionary selection with four deterministic byte-histogram groups, farthest-first centers and six assignment steps. No file labels provided to clustering. Train one native COVER dictionary per nontrivial group and include native incumbent as a candidate. Two actual mixed 96-record packs (one third source, one third CLDR/CRD, one third ELF; 64KiB each), development and separate source/ELF revisions and JSON span holdout.

All candidate payloads are the native LZRC compressor with current fallback codecs. Enumerate openings over the tiny fixed candidate set with two dictionary copies and exact record prices, choosing full records or first 16KiB probes. One eighth opening sample in pack order; probe prices scale by block size ratio and sample count. Rebuild actual packs, write only referenced contexts including both repair copies, verify all native content records and contexts. Native codec digest resolution supports several distinct context records in these controlled packs; no claim that all production maintenance/remote operations support them.

| Actual pack | Development bytes | Holdout bytes |
|---|---:|---:|
| Current single context | 1525721 | 1541684 |
| Reset | 1597236 | 1605639 |
| Fixed candidate oracle | 1502804 | 1516150 |
| Full sample opening, full assignment | 1506860 | 1516150 |
| 16K sampled opening, full assignment | 1502804 | 1522098 |
| 16K sampled opening, 16K assignment | 1502804 | 1522098 |

Probe assignment matches all 96 chosen-mask full assignments on both mixed packs; opening misses the full optimum by 5948 bytes on holdout. Current native baseline already closes most of the historical gap: oracle saves 1.50%/1.66%, and sampled/probe 1.50%/1.27%. Full price matrix 576 encodes costs 14.70/13.72 CPU-s; full 16K probe matrix costs 3.74/2.64 CPU-s; native single-context selection 1.73/2.27 CPU-s; histogram candidate training 0.208/0.191s. These matrix costs are not actual one-pass writer throughput. Candidate native full output still must be coded once following probe; no speed claim.

Held default, positive direction. Actual subset opening + per-group weighted assignment could remove almost all probes if behavior within each measured group is stable; next test the complete direct writer on different workloads and qualified lifecycle. Existing maintenance assumes one pack context in some carry paths (e.g. cold dictionary selection searches first record), so no new default without per-context live coverage, trailer and maintenance compatibility. Sources and exact empirical receipts in raw/. Reproduce Go 1.27, GOMAXPROCS=2 and corpus ZEROS3_LZRC131_ROOT, TestBacklogMulti161; initial compile diagnostic retained. No cumulative.
