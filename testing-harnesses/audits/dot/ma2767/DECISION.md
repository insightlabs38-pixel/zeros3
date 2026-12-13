# Legacy authority listings are sorted twice

Keep the externally consumed digest order (including duplicates) and
every shard's failure propagation. Independently test: skip per-shard
entry sorting when a final sort persists; use a checked fixed-length
decode and bytewise canonical shard comparison, preserving successful
mixed-case file decode. Do not skip opening empty/noncanonical
two-character directories or change visible records.

Use ordinary valid native directory trees: empty post-regroup shards,
uniform 24K filenames and a small mixed compatibility roster. Reports
must be exact, including listed duplicates, ignored unrelated entries,
and sorted results. Qualify listing and caller effects separately
before inferring a whole-store CPU gain.
