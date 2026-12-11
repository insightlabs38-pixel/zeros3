# LR527: decoder workspace is not one kind of memory

[Seneca, FAST 2026](https://www.usenix.org/conference/fast26/presentation/desai)
measures encoded, decoded and augmented data separately because their
reuse and memory costs differ. [Compression-Aware GPU Buffer Management,
September 2026](https://link.springer.com/article/10.1007/s13222-026-00560-w)
also separates the bytes moved from the effective bytes processed.
Neither models ZeroS3's Go scratch pools. The useful discipline is to
measure optional state at actual use rather than infer request or
process memory from a struct's nominal size.

DF74's DEFLATE decoder needs reusable Huffman tables on compressed
records, but padded input/output is only used on the short path.
From MA1588, the unsplit cold batch allocates 33,032 bytes; allocating
tables alone uses 13,832 bytes, and tables plus padded buffers use
32,536 bytes. These are allocator observations after clearing pools,
not resident bytes, bytes per GET, or a claimed throughput gain.
Retained allocation also depends on how many instances of each
temporary buffer a real concurrent mix dispatches.

Test plan: compare signed small, large and mixed requests using real
packs. Count each state actually constructed, report end-to-end
allocation separately, and check whether shrinking the smallest
scratch size avoids material allocations without proliferating pools.
Tail latency and dictionary/whole-range controls decide qualification.
