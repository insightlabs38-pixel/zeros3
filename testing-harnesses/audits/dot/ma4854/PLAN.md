# MA4854: declare already-known byte counts on selected buffered peer replies

MA4834 lost timing to an extra sizing pass; these handlers already
own a complete JSON buffer. Scope only successful v1 object describe
and chunk negotiate, and only 8 KiB through the existing default
64 MiB response bound. No new serialization pass, cache, changed wire
body, auth, replay rule, or ordinary S3 routes. Both rotated stock
arms must use the identical existing encoder.

Test real signed HTTP/2 with a persisted repeat-block large object,
a wide missing-digest negotiation, simple controls and actual failed
JSON negotiation. Price client+server allocations separately from CPU
and wall. An explicitly lower client bound should preserve the
oversize sentinel and no accepted body, though detailed error wording
can legitimately differ between header and streaming refusal. No blanket
header policy or default from this prototype.
