# MA2871 — Remove staging cost from the two-reader locator experiment

MA2865's two fresh readers reduced dense reopen wall time 26% but used
18% more memory and 5% more process CPU. First pre-size the exactly
known number of unique identity-cache entries. In a separate
comparison, compact staging records by deriving the existing first
run key instead of copying it, recording only identity success, and
bounding the post-threshold growth. Warm and remote paths remain
stock; existing cheap fallback remains unchanged.

Compare serialized fence, unchanged two-reader overlap, cache reserve,
and compact staging with exact signed and packed bytes. No production
default without cold/oversubscribed holdouts.
