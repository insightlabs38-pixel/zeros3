# MA2743: sealed standalone pack registry hint

Apply `sealed-immutable-pack-prefix-filter.patch` to exact owner engine
`fdb3c553890488ad1c9da2f38c94a96513e60944` from owner commit
`690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`. Zero-fuzz reapplication
reproduces the sealed engine in raw/engine.blob. Compared with the
physically timed MA2738 engine, only the generated source map/stamp
changed; every producer closure hash remained unchanged.

Ten focused and seven race groups passed, including many native
pack publications, signed handling, segment adoption/reopen, and
reader/PUT behavior during maintenance. The extracted exact
membership helper completed 158,121 fuzz executions without a
differential failure. Native Linux amd64 and arm64 builds passed.

[MA2740](../ma2740/README.md) is the physical timing receipt: from
8,192 packs, all six pairs improved, 39% paired median wall, 33% CPU
and 25% per-publication p95, with exact pack IDs and checked payloads.
The smaller control had no sustained loss. [MA2742](../ma2742/README.md)
did not qualify outside-lock construction; it is intentionally
excluded. No pack format or public policy changed.
