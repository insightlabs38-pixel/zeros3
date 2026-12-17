# MA4826: verify portable snapshot hash without retaining its frame

Paged snapshot load always reconstructs and hashes the full
legacy descriptor frame, even when its caller ignores the
returned bytes. Retain the exact SHA-256 and CRC32C identity
checks. Test a bounded frame hash with the same header and
payload; compute plain-string sizes without marshaling and
reuse canonical row encoding for escaped rows. Frames are
still materialized where callers need exact portable bytes.

Isolated native Go model on extracted exact DF123/124 encoder:
empty/null, escaped and plain strings, invalid time, extreme
sizes, exact SHA over header/payload/CRC; compare 70,000 rows
plain, sparse escaping and dense escaping normal/race.
Measure byte/CPU tradeoffs before trying a real engine path.
No snapshot format, page verification, hash, or default change.
