# MA4832: bounded portable hash for descriptor-only paged reads

Test-only guarded change from pristine DF123/124. Preserve the
existing page tree verification, validated canonical UUID and
encoded digest properties, row count, and exact portable
SHA-256 over header, JSON, and CRC32C. The ignored-byte view
may avoid allocating the full frame only after a matching
hash; exact frame requests still receive stock bytes. Limit
the initial test to wide page trees, not legacy reads, catalog
walks, or any format change.

Compare ordinary/race real signed legacy and paged full shows,
exact raw portable frame, existing restore/session/witness
outcomes, and restored real descriptor with a synthetic
portable identity mismatch (must reject before emitting a 200).
Measure combined local process allocation and elapsed separately
with real 24k-row fixtures. No full restore speed or disk claim.
