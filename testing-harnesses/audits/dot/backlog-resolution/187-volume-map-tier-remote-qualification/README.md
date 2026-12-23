# 187: Native volume-map tier remote qualification and cohort compatibility

Independent replacement for unit177 against exact DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, preserving the volume-map prefix policy and local delta/audit qualification. Found one important consumer of the generic root observer: the native remote offload prune-cohort key includes scope/bucket/key. Map-only placement policy must not create a distinct retirement root. Normalize the map selector back to the existing volume cohort key for offload grouping only. No authentication, remote ownership check, footer/digest proof, reader lease, eligibility, retention or publication order change. Both full scan/tier graph metadata selection and generic chunk order remain as in177.

Native owned-loopback S3 (normal RemoteInit, native tier rebalance + verified offload, ordinary role/fence checks), 10ms per actual remote pack/bundle GET, 64MiB sparse volume with 8MiB real data and explicit allocated zero extent. Same complete extent SHA and payload/zero checks after reopening, native deep verification. Two rotations per case; measure volume reader opening plus exact map-only extent scan separately from data read. Both stock and corrected no-split default produce identical physical initial 1-pack/1-object layout.

| Policy / target | Offload packs/objects | Map GETs | Map GET bytes | Extent/open wall median | Data GETs / bytes |
|---|---:|---:|---:|---:|---:|
| stock all cold, 16MiB |1/1|6|131072|51.56ms|7–10 /8388608|
| corrected hot map, 16MiB |1/1|0|0|1.22ms|2–3 /8404992|
| corrected all cold, 256KiB |1/1|6|131072|about50–60ms|7–8 /8388608|
| corrected hot map, 256KiB |32/2|0|0|about2ms|32 /8517051|

With conventional larger target, hot maps eliminate six actual metadata-path remote GETs and reduce shaped cold open from51.6→1.2ms (~42x in this local fixture). Small pack target creates fragmented data layout, correspondingly more data requests; keep explicit placement as a real tradeoff and report both. No third-party provider throughput claim.

Multi-pack cohort control: construct a map-only first native generation and 16 additional 512KiB data-generations, sealing each with the ordinary native path. Stock vs corrected default both offload exactly17 packs,2 objects,1 bundle,8,653,973 pack bytes,8,655,672 readback-verified bytes, same full extent SHA and10 map GETs/163,840 bytes, identical 16 data GETs/8,483,748 bytes. This directly exercises metadata-only and mixed pack ownership grouping. The existing cohort owner key is preserved rather than allowing placement selector to create another retirement group. Each actual body and native deep verification passes.

Accepted as unit177 compatibility successor, not an additional independent improvement count. Ordinary local tier selector/graph test, exact remote default/split panels, focused race on multi-pack cohort and hot-map remote case, compiled producer identity and patch replay blob recorded. This is the complete replacement individual patch against original DF143, not a cumulative patch. No G1/full qualification claim.
