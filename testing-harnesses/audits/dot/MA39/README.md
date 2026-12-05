# MA39: Remove work from exact archive replay and ingestion

**Native and signed qualification complete.** DF38 `7a97e801e273c9a56317590a25b14cfd5549bb70`, actual source coverage 70357–72405. Closed the uncovered stream range after MA34 rather than re-reviewing by shifted line numbers. No format, default, dependency or engine branch change. The audit carries four independent patches plus a composition-only experiment.

| Independent change | Five paired native or focused results |
|---|---|
| Do not collect tokens for headers that will not be predicted | Explicit Lua DEFLATE header encode allocated 2,590,228→2,088,660 B/op with one worker and 5,085,016→3,970,310 with three (−19–22%). The default one-worker prediction control allocated the same bytes and count. |
| Do not create completion channels for already synchronous work | One-worker explicit gzip encode 1,001→957 allocations; one-worker replay 1,080→1,034. Parallel jobs keep their completion signals and original FIFO delivery. |
| Store each exact zlib prediction tree's three planes in one allocation | Default one-worker Lua encode 2,955,020→2,752,532 B/op and 1,090→1,035 allocations. One-worker replay 1,079→1,025 allocations. Explicit one-worker control stayed at 1,001 allocations. |
| Double the already emitted prefix during overlapping Zstd match copies | Allocation-free 8 KiB copy at distance 1: 20,527→129 ns; at 3: 7,152→134 ns; at 512: 134→94 ns. Initial native Zstd elapsed changes were −6% for Lua and −30% for nginx, but both intervals cross zero; fixed-count CPU confirmation is supplementary; not yet scored. |

All four isolated builds reproduced stock's original gzip units, complete wire bytes, plaintext and seek offsets for Lua 5.4.6 and nginx 1.27.3; both worker counts were checked. Both Zstd frames were made from those authentic tar contents with Zstandard CLI 1.5.7 (specified levels and checksum), not approximations labeled as vendor Zstd artifacts. All five builds reproduced each frame's plaintext and compressed bytes and the skeleton/unit fingerprints. The separate overlap oracle checks 196 valid offset/length/capacity combinations against byte-at-a-time reconstruction.

Allocation figures are temporary Go heap per operation, not RSS or disk sizes. Header/queue/tree changes remove allocation and memory work without changing the persisted bytes. The distance-one result is intentionally a boundary case and is not representative of whole-stream throughput. Host elapsed tail was noisy; don't collapse positive allocation controls into end-to-end speed guarantees.

[Design notes](DESIGN.md) · [Freeze](FREEZE.md) · [Reproduction](REPRODUCE.md) · [Candidate patches](patches/)

The combined source also passed the new native gzip/Zstd replay and error-ordering checks under the race detector. Separately, signed existing-route gzip reads, Zstd reach feature/preparation, and checkpoint cancellation passed. The normal optimizer deliberately kept the Lua Zstd pair in CDC; signed Zstd qualification therefore used the existing **forced economic admission** in a disjoint scratch store. It produced native Zstd recipes for both versions, kept every verification check, and passed signed reads and deep verify. Across both codecs: 80 signed GETs, 8 HEADs and 8 PUTs over two versions each.

A supplementary run of the older exhaustive Zstd long-range fixture suite under the race detector was still running when this scoped audit closed. The results above rely on the new race-qualified exact corpus and overlap checks, separate focused range-feature and checkpoint tests, signed integration, and the standalone source build. No claim is made that the optional exhaustive race suite or additional fixed-iteration CPU confirmation has finished.

[Supplementary fixed-work CPU confirmation and bounded regression outcome](SUPPLEMENT.md).
