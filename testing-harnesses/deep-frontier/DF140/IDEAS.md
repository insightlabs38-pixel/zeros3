# Ideas beyond DF140
1. **Extents over chunks.** One row per 4 KiB block costs 32 bytes and one chunk record even for a long sequential write. A row that names a
   byte range of a larger chunk would cut map and pack-index bytes for imports about 16 times, at the price of partly live chunks: gc would then
   need a rewrite rule as repack has one. Fixed blocks were kept because liveness stays exact.
2. **Volumes in a running server.** Everything here works in-process next to online maintenance, but only the CLI on an offline store reaches it. A
   native route (`/_zeros3/v1/volumes`, ranged GET, a batched write with an expected generation) would need no new storage code, only an owner of open writers.
3. **Shared blocks between files and images.** ext4 stores file data on 4 KiB boundaries, so a file's blocks equal the image's blocks but never its
   content-defined chunks. A file object that also records its 4 KiB digests could be written into a volume without its bytes being sent.
4. **Tier rule for map nodes.** A policy that sends current data to a remote tier takes the map along. Keeping nodes in hot packs (they are about
   1% of the data) would make cold volumes open without a remote read.
