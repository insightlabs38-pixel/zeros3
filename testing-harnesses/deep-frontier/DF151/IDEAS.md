# Ideas beyond DF151

1. **One bundle for several roots.** Two volumes that are forks, or an image and the objects it was made from (DF148), share chunks in the store
   but not across their bundles. A file with several roots over one sorted chunk set would carry them once and be one recovery point.
2. **Restore in bundle order.** Chunks lie in digest order, so an extraction reads a bundle at random. On a disk that seeks, or from a pipe, one pass
   that writes each chunk to all its places would read in order, at the price of a table of places and random writes.
3. **Bundles in a bucket.** The in-place view needs only ranged reads: a list of records (56 bytes each) kept beside a bundle would let `bundle cat`
   fetch one file from a remote bundle with a few requests.
