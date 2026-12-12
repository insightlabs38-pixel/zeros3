# MA2196: Reuse scratch when writing the persistent remote page cache

Paired signed range restore on DF81, 7 repetitions, 2 modes, 2 phases, 2 visible objects (56 exact responses). Compared fresh cold fills (actual origin GETs and disk writes) and warm restart (disk hits, zero origin traffic). The pooled scratch only wraps synchronous write buffers; every page and the file images were exact and identical across all trials. Prefetch quiesces before the exact file comparison.

Cold-fill paired allocation ratio 0.818 (6/7 improved), wall 0.862 (5/7); median 77 writes and 1,261,568 origin bytes in both modes. Warm restart did not write cache pages: paired allocation ratio 1.005, wall 1.087 (3/7 for each), 77 median disk hits and zero origin bytes. Do not attribute warm timing noise to scratch. Test task-local scratch against the shared pool to avoid retaining cross-request buffers if possible.
