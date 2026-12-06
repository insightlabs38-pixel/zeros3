# MA154 candidate: exact suppression of doomed cold-codec setup

LR92 found the existing histogram admission a sound tradeoff in actual
challenged data. Audit work still paid when an encodeNative call cannot
produce an accepted stored representation. A single-block raw fallback
plus its table can never meet the existing 1/16 saving rule. Test rejecting
an already histogram-refused single block before LZRC matcher/model/output
scratch initialization, while preserving the ordinary independent DEFLATE
fallback and accepting inputs with only one histogram pass. Independently
test moving over-limit refusal ahead of table-entry and SHA work, and not
copying rejected raw bytes that mathematically exceed the final limit.

Keep exact codec and stored bytes, dictionaries and order of repeated
encoding calls, fallback behavior, metadata/reservations, and byte proofs.
Use real high-entropy WOFF2/PDF controls and raw entropy versus late
compressible, DEFLATE win, native win, mixed block, small and dictionary
cases. Measure per-call allocation, retained initialized matcher state,
and warm/cold timing. No gate, format or read-side policy change.
