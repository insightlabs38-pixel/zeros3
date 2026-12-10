# Bit-patch audit handoff
All patches are on `audit/dot`. Base: integrated DF65/DF66 at `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`.

- [MA1018](MA1018/RESULT.md): exact target-side source-index filter, the strongest result, with standalone patch. [Independent curl and dense holdouts](MA1014/RESULT.md) retained exact programs. Below 128 KiB stock remains. No stored-format or default-policy change; separate complete authority-candidate timing is underway.
- [MA1011](MA1011/RESULT.md): exact cross-source COPY join allocation, standalone patch. Fine-shard signed allocations fell 17–28% in screening; typical aligned control held steady.
- [MA1013](MA1013/RESULT.md): exact seed-word load reuse, about 7–8% less planner CPU before target filtering. This is a separate patch; its timing is not additive with MA1018. Resolve shared producer stamps and requalify combined changes.
- Keep source stride 4. [MA1016](MA1016/RESULT.md) denser sampling missed the multi-family storage gate; [MA1012](MA1012/RESULT.md) and [MA1015](MA1015/RESULT.md) did not justify additional caching or assembly changes.
- [16 KiB framing](LR-BITPATCH-GRANULARITY/RESULT.md) is active research only. Modeled lower narrow-read work costs ~0.5–0.6% owned bytes. Independently compiled, isolated native packed comparison is pending. No new wire format, no existing-store compatibility claim.

[MA1019](MA1019/RESULT.md) confirmed the target filter across whole authority-candidate preparation, not just the inner compiler: CPU 0.208× jq and 0.130× curl, with exact roots/bytes/dependencies. [MA1020](MA1020/RESULT.md) confirmed 17–49% fewer p95 returned pack bytes for warm 4 KiB ranges at 16 KiB frames and roughly 0.17% more ext4 pack allocation. Mixed local tail/wide latency prevents a default or format recommendation.
