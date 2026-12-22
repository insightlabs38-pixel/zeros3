# DF130 ideas (beyond this mission, not done), ranked by expected effect

1. **A name for encoded packs without hashing the body.** A rooted pack must be raw because its index names decoded bytes only. An
   index row that also held a digest of the stored bytes would let compacted packs be rooted too, and maintenance would drop a
   SHA-256 pass per rewrite. It needs a wider index row; join it to a format revision that is planned anyway.
2. **Compress what will be compressed anyway, when idle cores exist.** Text written raw is read, coded and written again by maintenance.
   Coding at ingest costs 4.3x the CPU per PUT, so it pays only when cores are idle or the client waits on the network. Needs a load signal.
3. **The object digest from the client's checksum.** With MD5 and the object SHA-256 both required by today's manifests, a PUT cannot go
   much below its present cost. A manifest that accepts a composable full-object CRC in place of one of them would. This is a contract decision.
