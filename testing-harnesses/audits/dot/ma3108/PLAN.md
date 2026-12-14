# MA3108 · Find one archived version without constructing every version

Replication and restore resolve one version ID under the store lock.
After consolidation, the existing path builds every history entry,
then selects one. Compare a checked projection that scans the entire
encoded history (including after the match) and materializes only
the selected row. No index, format, lookup priority, or missing
bucket/key/version change.

Use existing full decoding as the exact oracle for mixed encoding
flags and malformed tails. Warm paired persisted lookups include
first/middle/last/absent IDs and an unchanged timing control. Run a
real restore using the candidate and verify its payload after reopen.
