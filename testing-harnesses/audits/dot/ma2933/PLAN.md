# MA2933 · Repack source descriptors and exact liveness classification

Audit the physical carry stage, independently from authority bookkeeping.
The reader currently allocates a sorted usage slice, parallel entry slices,
a first-live-digest map and an index-to-entry map on every rewrite. It also
asks both liveness predicates for each candidate primary, repeating the
manifest lookup when only that table contains the digest.

Compare source descriptors (bind usage, entries, physical path and lead;
materialize the compatibility index only for cold carry) independently from
manifest-first classification in pack usage. Classify offline only; graph
and shared live-set behavior stay stock. Preserve the source-tier / first
live data digest / index order, exact pack identities, duplicate handling,
cold carry, dictionary exclusions and all validation before removal.
Measure signed ext4 repack with actual replacement writes and load the
existing locality, cold transport, fallback, and isolation controls.
Test-only toggles are not proposed for production.
