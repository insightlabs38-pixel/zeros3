# MA3496: exact clean count-only migration price
Exclusively scoped to migration costing. Use the preexisting
packPriceLen helper instead of creating a fresh per-target pack
writer for a payload that is never used. Current-storage still uses
the raw piece length. No rank/format/persistence change.

Six ordinary and five runtime-race groups, Linux amd64/arm64
builds and byte-exact forward/inverse. Both native policies actually
admitted deltas and served identical signed data after reopen.
Cache replay/revert, base corruption refusal, frame and producer
identity all passed. Production-sized 4 KiB and 32 KiB boundary
prices matched on raw, half-repeat and repetitive cases. Counting
won 43/45 isolated timing pairs against fresh writer creation;
these small-operation ratios are not whole-planner improvements.

MA3492 compares real whole plans and shows allocations lower on
both release families but no universal CPU winner versus reuse.
This standalone count version needs no extra cache field. Choose
it or a reuse alternative; do not stack the pricing trials.
