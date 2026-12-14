# MA2942 · Measure real headroom needed by legacy body migration

The MA2928 regroup patch reduces transient allocation but still
publishes and syncs all new groups before the first legacy unlink.
Measure actual ext4 st_blocks before movement, after sync/just
before first unlink, and after close/reopen. This is the authority
subtree only; do not convert logical byte size or allocator overhead
into filesystem traffic. Include a real tomb-shadowed stale file,
a coherent mixed live namespace, both short and multi-piece body
records, and an unchanged read-only peer view where applicable.

Use qualified MA2931 unchanged. Do not change migration behavior
before obtaining a budget. A future staged migration must preserve
a valid old or fsynced new source for each body, explicit legacy
writer exclusion and re-run after interruption.
