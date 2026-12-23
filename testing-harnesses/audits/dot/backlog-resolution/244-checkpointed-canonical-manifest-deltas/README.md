# Checkpointed canonical append-manifest delta chain

**Held alternative layout to forest192/240/243**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Can a simpler bounded delta chain compete with a hierarchical immutable forest? Use native append's previous verified stable prefix count (independently check actual row equality), explicit prior content-addressed root and canonical manifest SHA, full native metadata and exact mutable suffix rows. Periodic checkpoints retain the full canonical native bytes. Every step encoded as one component, same existing native segment component sink and per-append durability boundary. Each chain has a strict maximum depth equal to checkpoint interval, exact lengths and row/size aggregate conditions. On native store reopen, independently resolve each ancestor by CAS verified hash and reconstruct/compare every intermediate canonical native manifest SHA and each requested root. 129 actual native commits per series, CLDR/ELF at8/128MiB, four intervals each; all 2064 recovered original manifest digests exact and actual source final whole/deep pass. Root IDs retained only in test harness, not native root ownership.

Large cases; allocated file bytes and all-root restore (single observations):
| Family | Full interval1 | Delta8 | Delta32 | Delta128 |
|---|---:|---:|---:|---:|
| CLDR allocation MB | 4.735 | 0.745 | 0.319 | 0.213 |
| ELF allocation MB | 7.664 | 1.126 | 0.426 | 0.250 |
| CLDR all restore ms | 37 | 157 | 589 | 802 |
| ELF all restore ms | 58 | 103 | 309 | 1536 |

All 129 roots native CAS reads129/577/2113/8257 as intervals1/8/32/128. Long interval nearly matches forest240 storage but repeatedly reconstructs earlier canonical byte streams and is substantially worse for cold metadata: at128, ~12.5/15.1MB fetched across all CLDR/ELF roots versus 4.72/7.65MB full. Shorter interval8 still reduces retained allocation84–85% at large sizes and limits read depth. Small cases data recorded: interval128 physical0.147MB both vs full0.262/0.528MB, forest2400.139/0.143MB. Stage wall highly host-variable in these one-run lanes; do not claim stage latency win. Full path checkpoints include 38-byte test wrapper overhead.

The simpler checkpointed chain can be considered for an append-only local metadata engine with explicit ancestor lifetimes and adaptive checkpoint/sidecar replay, but it loses the forest's efficient cold range lookup (243). In either design a native journal/manifest root must bind physical identity and canonical semantics, the graph must retain all needed ancestors/leaves, and range readers cannot trust an uncommitted wrapper. Existing compatibility and recovery invariants unchanged here. No native new format or default; preserve as alternative reference, prioritize deep forest with warm compact served index if native qualification supports it.

Reproduce using the exact owner and included test on Go1.27 GOMAXPROCS=2, with ZEROS3_BACKLOG_244_ROOT pointing to paths in fixture.sha256. Run TestBacklogManifest244Chain. No cumulative work.
