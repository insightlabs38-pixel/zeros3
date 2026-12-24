# Ideas beyond DF174 (not built or measured)

1. **Compressors with forgetful tables.** Go 1.27, klauspost/compress and zlib-ng's middle levels insert only some positions, so a unit needs the table at its start. A warm-up from the last block start, or a
   small table of the entries that matter (as DF115 found for LZ4), would let their streams name their compressor too. Go 1.27 matters most: container builds will move to it.
2. **zstd by level.** Layers and packages compressed with zstd have recipes of several percent. libzstd's parse is also a function of plaintext and level, but its strategies are many and change between versions.
3. **Archive form by demand.** The archive profile is a choice for a whole store or prefix. Objects nobody has read for months could take it alone; the read prices exist, a read history does not.
