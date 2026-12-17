# MA4944: direct size callback passes parity; practical open cost still pending

The validated-size argument preserved the original root sequence, final cursor, prefix rejection, and totals across independent UTC/no-op and mixed callback fixtures in normal and race. Allocations were identical to their matching stock controls. At 2,048 entries the direct no-op ordinary wall median was 3.564→3.519 ms and race 67.575→68.820 ms. At 24 entries the ordinary no-op and mixed callback medians were slower (0.802→0.904 and 1.002→1.112 ms); the relative change is small in absolute work but repeatability prevents calling it uniformly neutral. No ordinary/authority speedup claim.

Use the real checkpoint-open holdout before selecting a combined stats patch. This direct design avoids the older nil-branch shape, but preserving exact output alone does not justify putting new cost on every validation path. MA4934 remains the qualified fallback.
