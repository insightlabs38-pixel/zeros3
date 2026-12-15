# Project binary history rows to selected prune facts
The current planner hydrates content type, manifest UUID,
ETag and per-row objects before selecting archive versions.
Prototype a disk-row projection that still validates each
encoded field, even for unselected versions. Materialize only
selected version ID, retained digest, timestamp, reason, size
and sequence. Preserve strict time cutoff, total examined, and
fallback to the original sorter for sequence wrap/disorder.
First compare actual encoded namespace rows with stock,
including legacy timestamps/identities and truncation. Do not
touch the durable planner path until native correctness and
memory win justify a clean view integration.
