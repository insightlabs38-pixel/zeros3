# MA2834: combined online-retirement patch

One exact-base patch composes [MA2830](../ma2830/README.md)'s tier-local
ordinal planner with [MA2831](../ma2831/README.md)'s empty-swap guard.
The first changes how a large plan finds its ordinals; the second
avoids publishing an unnecessary bitmap when there are none. The
existing lock boundaries, retirement bookkeeping, pack formats and
old-reader protections remain in place.

Five focused groups passed normally and under race, covering the
dense plan guard, empty/cancelled native swaps, republishing, old
readers, and producer identity. Both Linux builds passed (ARM was
compile-only), producer closures stayed unchanged, and the patch
reapplied with no fuzz. This is composition evidence, not another
performance matrix. Use this artifact rather than stacking the
individually generated source stamps.

[Combined patch](sealed-retirement-planner-and-clean-swap.patch) ·
[Race receipt](raw/race.log.gz). Reload-side filtering is separate.
