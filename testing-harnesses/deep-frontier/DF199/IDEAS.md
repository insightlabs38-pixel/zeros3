# Ideas beyond DF199

- **A directory as many objects.** The way back, from a tree into a bucket, still reads every byte, because an object's ETag and SHA-256 are flat. A tree file made of an object could remember
  that object's manifest; putting it back would then cost a row, as a rename does (DF188).
- **Unpacking an archive in the store.** A tar or zip object could become a directory in one request. Its members are not cut at chunk ends, so unlike everything here it copies all bytes; an
  aligned ingest of archives (as DF172 aligns arrays) would let members be named instead.
- **Holding a part of a chunk.** A range of 16 KiB keeps up to 256 KiB. `volume compact` stores such rests again; trees have no such command, only the rule for torn chunks.
