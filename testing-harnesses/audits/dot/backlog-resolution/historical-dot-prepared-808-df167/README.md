# MA3814 / MA30 archive CAR verified-range copy reduction
Independent exact DF167 native candidate, not cumulative on prior CAR geometry patch. Current CAR range decoder reads/verifies each touched whole block, then rebuilds full section into a temporary byte buffer even for one-byte payload ranges. Keep exact whole block proof and existing component access; write body-only ranges from privately owned verified body, prefix-only from canonical CID/length prefix, prefix-crossing only requested body prefix. Preserve exactly one writer call per touched section, same output and writer failure boundary, CARv2 wrapper/header/index unchanged. Whole decoder unchanged.

Actual valid native V1 and V2-derived/V2-exact-index CAR structures with genuine source fragments, mixed 128B–256KiB blocks and SHA256/SHA512/identity CIDs; native recipe and pack components, exact full reconstruction, partial ranges around CID/prefix/data/section/wrapper/index boundaries, matching native source read counts/bytes and writer calls, local controlled writer failure. Paired native packed same-block allocation and wall for 1/64/4096/full spans, normal/race/identity/replay. No new format, skipping payload proof, or remote throughput promise.


Exact original historical artifact sha256: 9a9043e9a130d748088fb78f3d98c2f8d539f28bd49101e10e305e182cce0605. Independent study or checkpoint; not a cumulative patch.
