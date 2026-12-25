# Ideas beyond DF158
1. **Bucket history as a root.** A typed, pinned root over a bucket's versions would let an archive keep object history itself, not only snapshots of it.
2. **Placing similar content by its bytes.** Order follows paths and places, so a renamed file or a shifted section lies far from its older copy. A sketch of each chunk
   would find it, but the plan could then no longer be repeated from metadata alone.
3. **Signed IDs.** A signature over the 32-byte ID would show who wrote an archive.
