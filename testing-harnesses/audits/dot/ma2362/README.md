# MA2362: isolate the whole read's cold sidecar cache

Follow-up to MA2358. The first probe measured exact replies but carried verified sidecars into whole requests from previous short lanes. Reset the parsed-index map, LRU order, and byte charge under their mutex immediately after purging the new serving store. Remove no persistent index or proof. Report occupied sidecar bytes/counts and compare required remote GETs and payload bytes. Partial and rotated signed lanes must still populate the verified index and restore exact bytes. Pending native results.

## Result

All 12,960 signed requests were exact. After an explicit cache reset, whole requests still loaded four verified sidecars in both stock arms and the candidate (45,687 charged bytes nginx; 64,947 zstd). In current native source a compressed whole read can call the same verified sidecar from `readNativeDict`. Source alone therefore rules out calling all whole-read sidecar loads superfluous. MA2365 isolates specific call sites and a dictionary-free deflate control. One cold nginx candidate made one fewer GET in one split, with equal bytes; do not attribute this to the candidate. No change to the dictionary verification path. Raw log split gzip/base64, decoded SHA-256 adjacent.
