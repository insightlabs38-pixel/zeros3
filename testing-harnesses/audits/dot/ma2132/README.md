# MA2132: compare absolute frame offsets through a real group roll

Start one native grouped authority log at 1,016,849 bytes and open
two simultaneous shared readers. Let the unchanged writer publish
26 more real verified generations across the 1 MiB group boundary.
One reader uses stock, the other suffix refresh plus sized read.
Every native agLoc (group, absolute byte offset, length and kind)
and complete winning record matches. Sequence advances from 1 to 2,
ending at generation 480. Ordinary object reads and full deep
verification agree on both readers. This is a correctness holdout,
not a throughput or byte-volume benchmark.
