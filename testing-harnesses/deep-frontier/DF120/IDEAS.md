# DF120 ideas (beyond this batch's scope)

- **Digest-only bulk manifest fetch.** Repair of many lost manifests is one request each (curl: 2,643 requests,
  ~0.86 s at 1 ms shaping, worse on a real WAN). A bulk request that names digests without lengths, answered
  with length-prefixed records each re-hashed by the client, would batch it. Needs a protocol version and a
  memory bound per batch (manifests can be up to 256 MiB, unlike chunks).
- **Durable repaired manifests as segment records.** Restored manifests are written as files (one fsync each).
  Committing them as inline records would batch durability, but needs a rule for a digest the pack index still
  maps to the lost pack; not attempted.
- **Range-only rebuild for an offloaded/cold tier.** The primitive in protect-range.patch reads only the shard
  ranges a lost range needs (12.8x less on syn3). Worth reconsidering only with authorized independent storage
  and a tier whose packs survive many maintenance cycles.
