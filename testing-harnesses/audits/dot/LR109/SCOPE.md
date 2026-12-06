# LR109: prove every base chunk's readable bytes and exact length

Compare current returning-body proof, request-owned returned bytes,
and discard-only verified length in native thin archive verification.
Measure physical/standalone costs separately on loose, raw packed and
compressed/blocked copies. Preserve exact SHA checks, native copy
ordering, in-flight publication, virtual fallback, length and errors.
No format or default change. Develop validated native patch only after
semantics and read-cost evidence justify it.
