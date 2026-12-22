# F48 ideas beyond this assignment

- **Pre-copy (rehearsal) seal.** Seal downtime is one hash of every file. A rehearsal image taken while the store
  serves, then a seal that hashes only files changed since (packs are immutable, the journal appends), would cut the
  stop to the changed bytes. Needs a stated trust rule for unchanged immutable files (name, size, inode, mtime) or a
  per-pack self-check; a weaker contract than today's full hash, so it must stay explicit.
- **Registry-backed handoff for local stores.** The handoff claim lives in the source directory, so two adopters that
  cannot reach it can both adopt. A single conditional object (If-Match) in an operator-chosen S3 bucket, as DF38's
  registry, would exclude them without consensus; it adds an operational dependency, not a compiled one.
- **Bucket view of an imported snapshot.** Read replicas built from bundles hold exact generations but serve them only
  through the native snapshot endpoints; a read-only S3 view of a pinned snapshot would make them usable by ordinary
  clients without a restore.
