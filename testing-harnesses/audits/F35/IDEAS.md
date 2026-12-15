# F35 ideas (beyond this audit's scope)

1. **Restore cross-request grouping at the segment level.** With publication units, `commitTxn` holds the journal lock
   while it waits for segment leadership, so every segment batch carries exactly one root group (batches == members
   in every F35 run) and grouping happens only in the root commitQueue (1.1-2 members at 500-600 req/s; DF67 saw 5-20
   per segment batch before units). Taking the journal sequence after the segment write, or letting the segment
   leader collect several root groups' records and units before one fsync (RocksDB WriteThread's leader/follower
   shape, Aether's flush pipelining), could cut fsyncs per small PUT below 1. It changes the unit/frame ordering that
   DF56's kill lane validated, so it needs its own crash matrix. Worth it only where flush is slow: on this host's
   0.1-0.2 ms FLUSH the knee is CPU, not fsync (F35 H1).
2. **One fewer SHA-256 pass per pack-path byte.** Pack-path PUTs hash every byte four times with SHA-256 (chunk,
   object, pack body while writing, staged re-read) plus MD5; the last two exist only for publication and were ~19%
   of server CPU at the mix knee. DF65 calls them contractual. A pack identity derived from the already-verified chunk
   digests and record framing (a Merkle-style pack id) would remove the body hash; the staged re-read could check
   per-record digests against the bytes already hashed on ingest if the read-back still proves the on-disk bytes.
   This is a format and proof-contract change, so it belongs to a DF with a format fence, not an audit patch.
3. **Reclaim dead publication units in small stores.** Each txn PUT leaves a ~241-byte unit record in its pack after
   it dies; gc cannot remove it and repack skips packs under DF20's 25% benefit rule, so stores of 1-4 KiB objects
   keep ~10% extra bytes (F35 footprint). Options: count dead units toward the benefit rule with a lower threshold
   for unit-only dead bytes, or fold units into a sealed segment's index instead of a pack record once the journal is
   fsynced. Needs DF75's footprint cohorts and the unit recovery tests.
4. **Priority between bulk and latency-sensitive work inside one process.** P1 (bytes-in-flight gate) and P2 (yield
   every 1 MiB) both cut latency-sensitive p99 by 30-67% but pushed the cost onto medium PUTs and ingests. A design
   that gives bulk hashing a bounded share of CPU only while latency-sensitive requests are queued (SILK-style
   opportunistic bandwidth, applied to CPU), with an explicit target for medium-object latency, might keep most of
   the small-request gain without the 2-5x medium tails. Needs a two-core load generator so the 800 req/s regime can
   be measured (F35's S3 was void).
