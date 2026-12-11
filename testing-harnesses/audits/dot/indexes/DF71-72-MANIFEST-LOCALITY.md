# DF71/72 manifest locality research handoff

This is an experimental line, distinct from the qualified [LIST serving patch bundle](DF71-72-LIST.md). No default, pack format, mainline, or rolling-upgrade policy changed. Base: `7f46a23d99a45afe261c205eeb7067023cfeaf32`.

- [LR474](../LR474/RESULT.md) and [MA1391](../MA1391/RESULT.md): existing independent records can be coalesced on key-ordered layouts. Verified native read counts fell from 1,000 to 6–9 on three ranked layouts. Signed response benefit was smaller, especially on rich metadata. [MA1393](../MA1393/RESULT.md) checks the actual locator-swap/serving-epoch lifetime.
- [LR475](../LR475/RESULT.md): both variants retained exact data and equal allocated pack bytes after real history expiry and GC. The plain cohort actually rewrote 371 records; the rich second repack did no work. The latter is not proof of survival through a real rich rewrite.
- [LR476](../LR476/RESULT.md) / [LR477](../LR477/RESULT.md): reuse validated object-root projection and keep ranks only for selected roots. Sparse 32k namespace scan allocated 82 KiB instead of ~11 MB; native one-source allocation 68→63 MB with identical pack IDs. No consistent rewrite-speed gain. [LR478](../LR478/RESULT.md)–[LR480](../LR480/RESULT.md) did not establish a better whole-rewrite variant.
- [LR481](../LR481/RESULT.md): full manifest-first moves point object bodies farther from their manifests. Do not put it under a blanket default. [LR482](../LR482/RESULT.md) and the corrected [LR483](../LR483/RESULT.md) model the tradeoff; [LR484](../LR484/RESULT.md) writes real four-key tiles; [LR485](../LR485/RESULT.md) writes real 4 KiB encoded-length tiles.
- [LR486](../LR486/RESULT.md): O_DIRECT file-record replay, 672 / 930 / 659 KB per 96 point requests for ordinary / full rank / byte tiles. This does not time a signed HTTP endpoint or rule out hardware caching.
- [LR487](../LR487/RESULT.md) bounds serial scratch; [LR488](../LR488/RESULT.md) reuses the bounded parallel encoder with exact IDs and a rich/history race check. Its baseline is serial tiles, not the ordinary parallel writer.

[LR489](../LR489/RESULT.md) prices exactly that stock-parallel comparison: adaptive tiles add about 2 MB of total allocation; targeted stage time was near stock or lower, but whole maintenance timing was mixed. Treat geometry as demonstrated and the default decision as open.
