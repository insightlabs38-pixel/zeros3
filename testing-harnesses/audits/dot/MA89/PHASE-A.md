# MA89 phase A: Defensive exact output and range replay

A benign local short writer was previously reported as success in both worker modes. A later source read error could also overwrite an earlier ordered writer error. Both are corrected under local injected I/O failure tests. An interior empty range used four component reads and a write call; after initial argument validation it now touches neither source nor sink. Definition-level activation moves the same maximum-level checks to seek and normal run boundaries.

Five paired core-pinned repetitions separate filling/counting definition runs and bounded value capacity, a single predicted dictionary index, and segmented physical output. The combined parts variant retains exact output, component and byte receipts for 616 successful fixture/mode slices (11 physical files × 2 scheduling modes × 28 reads) plus 16 eight-client NYC-derived LZ4 range receipts. It reduces cumulative allocations on Arrow Snappy V2 whole replay from ~4.96 to ~3.57 MB and on the small-page NYC Zstd whole replay from ~23.69 to ~16.24 MB. One unsupported Brotli producer remains a decision control.

No production format or cryptographic proof changed. Wide-table lazy state and queue byte-cap alternatives are measured separately before final selection.
