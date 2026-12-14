# MA3083 · Clean first-page-only LIST fill sharing

Combine the qualified pinned capture with a bounded per-key fill table
on each existing page-cache shard. Only the first LIST seek uses it.
Other callers and subsequent LIST pages use the stock path. A filled
page is shared only after the existing CRC/structure checks; waiters
retry ordinary reads after a failed fill. Oversized/no-admission pages
bypass the fill table. No hash, layout, cache budget or format change.

Clean qualification requires exact pinned-generation behavior, bounded
same/distinct-page handoffs with actual checked read counts, a failing
leader and normal fallback, preserved uncached behavior, existing healthy
and corrupt LIST controls, race and both Linux builds. Keep the separate
mixed and cold-delay receipts; do not claim measured end-to-end timing
for this clean composition before a holdout.
