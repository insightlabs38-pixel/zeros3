# LR443: single-kind training loses the mixed native pack benefit

**Decision: keep mixed COVER training.** Held evaluation and actual
record encoders stayed stock; only the training half changed
(mixed, manifests-only, bodies-only). Three alternate rounds per
configuration across Lua/libpng, jq/Pingora, wide transfer and
size-matched random controls: 6,912 exact signed reads and deep Verify
in all 72 arms. Compare only within each cloned source fixture.

| 4 KiB context case | Mixed allocated | Manifest-only | Body-only |
|---|---:|---:|---:|
| Lua/libpng | 69,632 | 73,728 | 73,728 |
| jq/Pingora | 139,264 | 172,032 | 147,456 |
| Wide curl/Pingora | 1,110,016 | 1,638,400 | 1,175,552 |
| Matched random | 348,160 | 348,160 | 348,160 |

The Lua variants no longer paid for a context. In wide data, a
manifest-only training set retained all 1,358 encoded manifests but
cut encoded object bodies from 1,356 to 586 and raised allocation
47.6%. At stock 16 KiB, narrow training also failed to improve any
allocation outcome. Some CPU/read samples favored rejecting context,
but those trades do not improve storage at equal behavior. A short
IoT prior's data-domain gain did not transfer to separately training
the existing mixed-pack dictionary. No default, new context scheme,
wire change or additional semantic classifier recommended.
