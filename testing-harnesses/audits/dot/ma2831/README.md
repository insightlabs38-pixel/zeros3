# MA2831: preserve the clean locator on empty retirement

The one-site guard only publishes a new pack snapshot if at least one
physical ordinal is actually retired. Existing retire bookkeeping,
hold/release, physical files and the old-reader gates remain unchanged.
Without this guard, the stock path supplied a nonnil all-zero bitmap
and made an otherwise clean inventory ineligible for locator generation.

Both empty and canceled retirements kept the same clean snapshot,
wrote the isolated test locator generation, and returned exact signed
ranges and deep contents. Six focused groups passed normally and under
race, including true retirement, concurrent maintenance, republishing
and old readers. Both Linux builds passed, producer closures stayed
unchanged, and the patch reapplied with no fuzz.

This fixes the private locator invariant; the exact data was readable
before and after. Do not infer how often the empty retirement occurs
or combine this with a throughput claim.
[Patch](sealed-keep-clean-empty-swap.patch) · [race](raw/race.log.gz).
