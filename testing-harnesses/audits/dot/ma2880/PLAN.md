# MA2880 — Clean large-run metadata streaming qualification

MA2876 found 24.2% lower full-reopen allocation with exact metadata
borrow plus descriptor capacity. Implement a clean large-run-only
decoder for runs of at least 65,536 rows. Preserve the small-run
decoder, native format, integrity ordering, full typed arrays, and
the row-body checks unchanged. Borrow only until the next read,
verify sequential CRC32C, and reserve exact descriptors only after
their table checksum passes.

Qualify on the natural million-row pack tree and default threshold,
signed ranges, ordinary corrupted copied metadata rejection, existing
native run recovery tests, producer stamp, and Linux amd64/arm64.
Publish a case-scoped combined patch on top of the dense fence; do
not fold in worker or separate covered-descriptor reservation changes.
