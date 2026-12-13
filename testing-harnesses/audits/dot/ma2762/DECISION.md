# Seal MA2757's two independent projections

Require code to match the diagnostic behavior without switches; seal
each patch independently against the unchanged owner blob. Recheck
all three exact inventory, report and byte digests on each candidate.
Qualify B9 lifecycle, mixed legacy, fault/concurrency, maintenance and
producer-identity under race; build Linux amd64/arm64 independently.

Inventory also replays six order-alternated matched publication
pairs against the pinned owner. One goroutine lists while a second
publishes 64 real grouped authority records, starting with 8,192.
Check sorted exact subsets during overlap and full roster on reopen.
If writer p95 rises >10% with five of six pair losses, or overlap
coverage fails, do not recommend the patch on those data. Maximum
duration is descriptive; no external traffic or full root suite.

The first harness sampled the writer only before a listing; all writes
could fit inside the initial listing and falsely produce zero overlap.
Preserve that failed attempt and its source. Gate instead on the
durable publication counter changing during the list interval, with
the first interval sampled before releasing the publisher.
