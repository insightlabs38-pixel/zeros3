# MA70 phase A: FIFO allocation and frame scratch

A circular ghost FIFO preserves insertion/hit/eviction order across three
wraps. In repeated one-shard first-touch scans warm cost fell from 175 to 2
allocated B per operation while capacity settles at 163,840 queue bytes.
All-shard scans measured 201→37 B per operation and 2,997,760→2,621,440
reserved queue bytes. The ghost map is a distinct unchanged cost.

With real native bit-patch layout, verified members and exact output hashes,
256-byte-member 128-byte ranges allocate roughly 234 KB→122 KB and fetch
the same 34,305 logical body bytes in 130 calls. Bit-frame scratch is reused
only within one request and for owned reconstructed output. No codec,
format, output proof, per-object work budget or cache size change.
Native contention, seed-index qualification and ordinary suites are ongoing.
