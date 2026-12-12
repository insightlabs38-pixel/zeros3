# MA2281: Share exact lazy leaf paths across GC and tier census
Standalone alternative to MA2278, for integrated DF82/DF83
`0796cc9ed88035b0f0ab2eb330faddd6a65dd936`, engine blob
`649a7525f33c60466fbab33a24e5dac106814c97`. Result
`f1a2109941d002bde5924e9fe45a6381f2b6d697`. Apply with zero fuzz.
Do not stack patches.

The unexported walker preserves lexical depth-first directory order,
root Lstat/non-following semantics, and ordinary error propagation.
Only an eligible GC candidate needs a full leaf path. The tier census
does not need a full leaf path at all. The same native Info calls
report lengths and ages in their original callers; scope, ordered
budget and actual deletion/placement policy remain unchanged.

| Native scope | Allocated-byte ratio vs two original labels | CPU ratio vs stock A / B |
|--|--:|--:|
| Quiet active-graph GC list | 0.753× | 0.886× / 0.926× |
| Expired full GC list | 0.795–0.796× | 0.926× / 0.955× |
| Expired budget 32 | 0.960× | 0.988× / 0.983× |
| Tier census all live | 0.892× | 0.949× / 1.050× |
| Tier census selected | 0.800× | 0.864× / 0.862× |

All 135 read-only lists/maps exact, plus separate ordinary lifecycle
coverage. A/A timing is a guard against overclaiming. MA2280 measured
the broader quiet native pass separately using just the GC optimization;
there is no whole-rebalance performance claim here.
