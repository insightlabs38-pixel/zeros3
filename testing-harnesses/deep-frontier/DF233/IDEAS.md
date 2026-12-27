# DF233 ideas (beyond the mission)

- **A whole proof of only what changed.** In place, a rooted pack is proven record by record: after the first read has proven the sound
  records, only the records under rebuilt slices (and the fixed bytes around them) need proving again. That would take the repair from two
  hashes of the pack (slice digests and record proof) to one. Unrooted (old) packs still need the whole body hash.
- **Bodies that no local file names.** A sidecar lost after the last generation leaves its stub unreadable and its object unnamed. For a
  single-pack object (`packs/<id>.pack`) the sidecar could be rebuilt from the bucket (HEAD, the stub's own index and read index, one read
  of the object to its digest); bundles would need their member list in the bucket.
- **Sidecars that prove themselves.** A digest inside the sidecar (a new sidecar version, fenced) would make damage that still validates
  visible without the generation, also at registration.
