# MA3429: owner redo preflight without an allocation per unit
The owner path separately reads already-present journal frames into
one freshly allocated slice per unit. Price reusable exact scratch,
then contiguous batches of at most 128 KiB, using real dense and
multipart-interleaved journals. No journal gaps are read through.
A failed prefetch retries the original exact unit read, preserving the
first mismatch/repair boundary or error. Neither arm bypasses unit
authentication, sealed-history proof before redo, or the write/sync.
Observe exact lost/torn/zeros/holes outcomes and refusal on a gap.
