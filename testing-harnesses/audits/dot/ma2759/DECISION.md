# Sealed record-group reopen allocation

The seal starts with a validated frame count. Use it only as a
bounded allocation hint (at most 8,192 entries), leaving exact
field verification, length checks and fallback behavior unchanged.
Compare separate tiny and many-small-record native group directories
through repeated file opens and exact older/winner reconstruction.
Measure sealing-index reload only, not append or S3 service. Every
record and explicit retirement must match; do not alter the seal
format or report gains from malformed data.
