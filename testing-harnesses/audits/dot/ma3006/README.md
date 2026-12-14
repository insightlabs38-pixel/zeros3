# MA3006 · Verified binary rows accelerate current export planning

After the bounded map, reuse a private pack handle and consume
the existing fully validated binary chunk rows. Every manifest
is still independently hashed against the expected identity.
The writer and import path are unchanged. Both production
arms had 132/132 packed manifests; loose arms had none.

| Manifest | Loose CPU / alloc | Packed CPU / alloc |
| --- | --- | --- |
| ZMF2 | 0.502 / 0.454 | 0.397 / 0.326 |
| ZMF4 | 0.490 / 0.454 | 0.438 / 0.326 |
| JSON | 0.948 / 0.999 | 0.900 / 0.746 |

Ratios are medians of six matched pairs. All 24 binary timings
and allocation pairs improved beyond A/A. JSON packed
allocation fell 25%; its timing tracked A/A, as did loose JSON.
All 108 native plans and 36 full/delta exports matched; existing
canonical and write-failure checks passed. These are planning
measurements, not yet whole-export timing or a clean engine
release. MA3007 checks the end-to-end effect.
