# MA886: retain exact Snappy predictors; eliminate overhead without disabling them
Four native SST fixtures × nine pairs on pristine verified DF64. The existing NoPredict encoder setting intentionally changes the storage recipe but not the source bytes, grouping or range behavior. All 72 timed constructions retained exact input identity, stable same-mode root digests, identical ordered group digests, native exact source ranges and full digest verification for both modes.

| Fixture | CPU without predictor | Allocation without predictor | Serialized recipe | Packed-price proxy |
|---|---:|---:|---:|---:|
| wide Snappy | .924 | .815 | 3.926× | 1.453× |
| source-derived curl | .874 | .784 | 19.921× | 18.898× |
| source-derived jq | .862 | .939 | 29.506× | 29.595× |
| source-derived nginx | .998 | .835 | 26.088× | 26.192× |

Ratios relative to incumbent. CPP15 matched 4,688/4,860 curl blocks, 177/178 jq, and 482/487 nginx; wide generated input was predominantly the Go variant, so don't generalize from that fixture alone. These proxy measurements are for recipe bytes, not total physical store. Do not disable prediction. [MA889](../MA889/PLAN.md) separates exact C++ predictor input copying and scratch overhead without changing encoding priority, recipe root IDs or response bytes.
