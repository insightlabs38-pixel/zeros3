# MA1213: qualified whole-reader same-bundle page coalescing

**Selected as a standalone scheduling patch.** Join touching or
overlapping aligned spans of the same immutable remote object after
preserving stock within-pack merging. Whole manifest reads only;
partial reads, small RAM caches, a busy ahead budget and oversized
plans use the stock scheduling path. Dispatch still enforces the
stock budget. No new format, transport, proof or residency policy.

Seven scoped groups passed both normal and race, including 162 exact
signed replies each across 2/8/64 MiB, independent and bundled packs,
whole/interior/local-prefix controls, offload/recall, raw/DEFLATE/LZRC
spans, and producer identity. At 64 MiB, the clean variant repeated
4/1/1 GETs for curl/Pingora/SQLite respectively in each normal whole
read with unchanged wire bytes. Linux amd64/arm64 built; ARM wasn't
executed. No WAN latency claim. MA1219 separately checks deliberate
busy-budget fallback and overlapping reads on this exact artifact.

The DF69/70 patch reapplies with zero fuzz and has the same producer keys.
