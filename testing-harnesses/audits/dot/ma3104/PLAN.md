# MA3104 · Avoid duplicate adjacent keys in the live graph dirty log

The live graph clones, sorts, and deduplicates dirty keys before
comparing snapshots. Repeated writes to the same key can nevertheless
exhaust the log between marks. Shadow the existing append vs skipping
only an already-last key in the same log and mark epoch. No maps,
cross-epoch suppression, optimizer hint changes, or history changes.

Use real puts and deletes, a private bounded-log control, and compare
every incremental result and root multiplicity with a full scan.
Check adjacent, alternating, and distinct keys across two marks.
Keep ordinary overflow and transient-root tests; don't extrapolate
timing from a deliberately small cap to the production default.
