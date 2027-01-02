# Beyond DF270
- Merges of collections that go into documents that both sides changed: three-way by structure, conflicts as paths. The patches of both sides from the base are there (JSONDiff).
- Documents above 16 MiB: form and edits would carry them (another level of groups); every reader of whole values, and the limit of a batch, would have to learn streams.
- Compression of a group's segments as one block when they are packed: most of what structured documents lose to long chunks.
- A digest of segments' digests as a condition and in scans, so that nobody asks for the SHA-256 of a structured document.
