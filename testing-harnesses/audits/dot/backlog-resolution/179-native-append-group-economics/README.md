# 179: Natural group commit for independent append streams

Independent native DF143 study. DF143's open question of one commit for multiple streams should distinguish durability barrier throughput from an explicit atomic multi-object API. Native append publication already goes through the ordinary ordered publication path; measure naturally co-arriving original independent stream requests, without weakening durability, changing limits, inserting delay or creating a speculative batch API.

Actual ext4 store, 4/16/32 independent streams, 48 rounds of 1KiB append per stream, authentic CLDR/CRD bytes. Serial synchronous requests compared with all independent streams sent concurrently within each round. Two interleaved rotations, exact journal write-before-sync native hook count. All twelve lanes reopen and compare complete bytes for every stream and verify deeply. Medians:

| Streams | Appends | Serial durable groups | Concurrent groups | Serial/concurrent wall | Serial/concurrent p50 | Serial/concurrent p95 |
|---:|---:|---:|---:|---:|---:|---:|
|4|192|192|96|174.3/99.1ms|0.776/1.623ms|1.634/2.636ms|
|16|768|768|104|933.3/232.9ms|0.861/2.553ms|1.918/11.033ms|
|32|1536|1536|107.5|2657.3/184.7ms|1.132/2.371ms|3.546/5.911ms|

Native co-arrival gives 1.76/4.01/14.38x throughput improvements and 50/86.5/93.0% fewer native durable groups. Per-operation acknowledgement latency increases, so throughput does not imply latency improvement. Same native requests and bytes, no new atomic multi-root guarantee. Real ext4 host timing noisy; group counts are stable. This resolves a useful part of the backlog through existing native capability rather than unnecessary code. A combined atomic request is a distinct semantic feature; it may still benefit remote client request overhead but must use exact independent checks and existing journal publication semantics. No native accepted change; no cumulative. First combined research compile failed an unused import in another test; corrected without touching engine. Reproduce with provided focused test and exact owner engine.
