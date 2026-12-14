# LR884: Derive scoped counters from already-validated Stats inputs

[Primary work](SOURCES.md) motivates sharing genuinely equivalent
inputs rather than adding a counter ledger. Walk three actual
curl and three libarchive release archives, identify retained
prior versions by changed member SHA, and compare separate scans
to streaming scalar counters over the same captured record lists.
Multipart schedule and extra/empty buckets are synthetic controls.

Twelve bucket/prefix/key/empty/absent scopes matched exact counts
and bytes without one name taking a different retention role.
Curl had 4,594 current rows, 3,622 historical rows, 1,545 upload
sessions and 797 part slots; libarchive 1,703/650/581/346.
The first redundant materialization touches the whole current set
even for one key. Existing reachability still validates every
current/history/upload root; this exercise does not remove proofs.

MA3236 tests dropping only that first duplicate current capture.
Further fused counters could avoid the separate history/upload
copies on a *stable* shared-open view. For example, the curl exact
key and empty/absent scopes matched zero part slots, despite the
stock materialization visiting all 797. These are operation counts,
not allocated bytes, IO savings, or permission to share across
concurrent snapshots. Scope and corruption behavior need native
proof before new routing.
