# LR829 · Price deciding records once within a stats capture

[GogetaFS, FAST 2025](https://www.usenix.org/conference/fast25/presentation/pan)
removes duplicated dedup metadata at the filesystem layer.
[CoFS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/wang-li)
shows how fixed keys enable compact lookup, but its immutable
image is unlike a live ZeroS3 store. Do not persist a new table
or treat DF92's directory names as proof of size, freshness or
data integrity.

DF93 already keeps the successful authority listing. Exact
storage accounting asks for record size in a total loop and
again in live/orphan loops. Replay a sorted union, pricing a
digest once and forwarding the same value to each applicable
total, including missing-from-list classifications and repeats.
Forty seeded small controls and five shape controls matched
all three sums. At 8,192 fully classified records the size
probes were 16,384→8,192; at 100,000 mostly unclassified,
128,000→100,000. This measures logical operations, not native
latency or physical reads. Per-digest reuse does not magically
make a large stats scan atomic under concurrent writes.

Keep the larger merge separate until MA2969 measures the
lower-risk removal of a redundant index lookup inside each
size query. Only try a native merge if authority accounting
still matters after that, and preserve the older missing-file
and malformed-input behavior. Run `python3 lr829/replay.py`.
