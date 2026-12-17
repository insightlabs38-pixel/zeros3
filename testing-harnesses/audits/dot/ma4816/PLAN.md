# MA4816 candidate gate: actual buffered restore inventory

Only pursue a production-shaped candidate if MA4814 establishes
a useful tradeoff against the cheapest stock control. Slower
or model-only memory evidence is not enough to choose a default.

Preserve the current snapshot show exchange and size limits.
Only the two restore consumers of a full show inventory
(restoreNamespace and its same-store batch mapper) need entry
keys to plan, then issue their own signed current descriptors.
Keep the ordinary CLI show/list and other commands unchanged.
A candidate buffered decoder must use the same received bytes
for stock fallback and preserve the original typed error and
zero-publications behavior on an invalid whole reply. Do not
start issuing restores during incremental decode or re-fetch
a potentially different snapshot to decide how to interpret it.

First real owner differential: legacy and paged snapshot
responses, matching/different peers, no entries, typed error in
the last row, transport short response with existing retry
behavior, fallback, same-store partial batches, conflict and
deleted snapshot witness. Measure actual signed replay CPU
and client/server memory separately with a wide namespace,
including small-request controls. Admit no broad option without
runtime data; preserve existing DF89/100/121 assertions.
