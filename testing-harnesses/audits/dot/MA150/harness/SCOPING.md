# MA150 candidate: offload read-index construction, not cache lookup

Original finding in closed DF44 onward: buildRemoteReadIndex builds two
growing byte slices, copies payload into the final flat wire and allocates
a temporary table on every restartable record; dictionary payloads allocate
independently despite being immediately copied. It also reads each blocked
header for dictionary citation and again while visiting data. Memory wins
need not weaken the full pack SHA, per-raw-record SHA, validated restart
table, dictionary selection, wire bytes, ordering or sidecar/stub protocol.

Compare independently: (A) reusable private staging for raw/blocked/dict
temporaries without returning borrowed data; (B) pre-count exact directory
rows after citation walk, allocate directory once, append verified payloads
directly at the final body; (C) exact byte-capacity pre-sizing only if the
header metadata is already available without another read/alloc pass.
Record negative controls for over-allocation on only-short ineligible packs.
Do not skip the full-body pack proof or reuse another observation across a
publication boundary. Consider readAt counts separately from heap/CPU.
Build actual pristine raw+blocked+LZRC(dictionary) sealed packs; parity full
wire/build omissions, sidecar GetRange, cannot publish on failed pack proof.
Keep cumulative engine changes on audit/dot as patches only.
