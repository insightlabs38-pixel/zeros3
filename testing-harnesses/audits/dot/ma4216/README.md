# MA4216: one parse of the authenticated Parquet recipe

The serving adapter now passes the immutable recipe head and verified
member list directly into the parser. Range, whole decoding and
reachability consume that one validated structure instead of copying
the wire form and parsing it again. Preserve the existing serialized
helper for compatibility and leave standalone recipe bytes unchanged.
Verify the split head ends exactly and declares the actual member count.

| Native recipe adapter, allocation calls | Incumbent | Direct split |
|---|---:|---:|
| 192-column genuine file | 57,478 | 28,738 |
| 768-column genuine file | 63,240 | 31,619 |

Twelve repetitions per adapter on each already opened recipe.
Counts apply to the parser adapter, not the signed HTTP call or
whole file; no throughput claim. Exact old/new parsed structures
and signed whole and concurrent range bytes match. The two early
harness issues are retained with receipts rather than hidden.
[MA4232](../ma4232/PLAN.md) profiles remaining allocations.
