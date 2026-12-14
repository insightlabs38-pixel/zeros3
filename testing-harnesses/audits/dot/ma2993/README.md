# MA2993 · Clean guarded query order passes native and race

Exact integrated DF92/93 owner. This patch includes MA2986
ordinals and the one-fifth sampled-miss guard. Short,
clustered, remote and disk-locator cases keep the existing
order. Other queries may sort manifest ordinals by physical
position; the actual reader still resolves, reads and
validates the manifest normally. No new persisted metadata,
wire change or environment knob. Sampling is at most 256
local locator probes.

Ten focused groups passed normally and under race. A real
4,096-object packed fixture entered the guard and matched an
independent oracle; another 18 signed queries matched while
32 unrelated objects published and rolled segments. The
existing encoding/damage and integrated DF92/93 oracles
passed. Exact reapplication, unchanged producer closures
and Linux amd64/arm64 builds passed.

Standalone: `sealed-df9293-guarded-manifest-order.patch`.
The [MA2992 timing](../ma2992/README.md) is layout-specific;
MA2994 checks fixed foreground work during concurrent queries.
