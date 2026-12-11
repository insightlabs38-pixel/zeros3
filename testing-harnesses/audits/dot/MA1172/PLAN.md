# MA1172: reuse same-geometry COVER scratch during small-record repack

The stock small-record dictionary trainer allocates two 2 MiB arrays plus
sample concatenation for each batch. Preserve the hash width, hash
collisions, sample order, scoring, dictionary size and exact dictionary
bytes; use reusable arrays only within one maintenance compressor, never
across tasks or in cold larger contexts. The writer must still validate and
publish exactly the same pack bytes. Check one vs many native pack batches,
actual dictionary adoption/rejection, read-back, total allocation, retained
scratch capacity and process CPU. Isolate from LR440 size changes.
