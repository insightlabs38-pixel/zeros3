# MA2362: isolate the whole read's cold sidecar cache

Follow-up to MA2358. The first probe measured exact replies but carried verified sidecars into whole requests from previous short lanes. Reset the parsed-index map, LRU order, and byte charge under their mutex immediately after purging the new serving store. Remove no persistent index or proof. Report occupied sidecar bytes/counts and compare required remote GETs and payload bytes. Partial and rotated signed lanes must still populate the verified index and restore exact bytes. Pending native results.
