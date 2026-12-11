# MA1296: small maps help no-op frame preparation, not durable apply yet

Three test-only arms: stock in-memory resolution, short-ID scans plus
lazy history copying, and both plus small pinned-digest scans. All
180 timed cells prepared exactly the same ordered changes, kept rows,
retired digests and removed counts. The fixture covers repeated keys
within the frame, missing valid IDs, and a manifest that must remain
pinned after a real restore changes the current root.

| Preparation lane, anchored to stock → both | Allocated bytes | Median time |
|---|---:|---:|
| Live, 256 shorter histories, absent IDs | 14,352 → 6,144 | 47.7 → 22.5 µs |
| Live, 48 deeper histories, absent IDs | 10,384 → 1,152 | 23.7 → 9.8 µs |
| Reopen, 48 deeper histories, absent IDs | 407,024 → 397,792 | 496.9 → 468.1 µs |
| Reopen, 48 deeper histories, dense removal | 688,064 → 688,000 | 628.9 → 623.9 µs |

This measures read-only preparation under the store mutex, not an
append, synced apply, or reclaimed disk. Benefits concentrate in
mildly busy or entirely no-op live frames; deep persisted work is
still dominated by row decode. Preserve the candidate but don't
make it a separate apply default without end-to-end evidence.
