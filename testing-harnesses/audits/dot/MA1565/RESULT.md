# MA1565: unroll the ordinary LZRC literal loop

Expand the eight-bit ordinary-literal loop by factors 2/4/8.
Leave the matched-literal path and actual range arithmetic
unchanged. Seven valid release/preset/control streams recovered
every byte and ended in the identical adaptive model in all
four arms. Logged actual normal and matched literal counts.

The eight-bit unroll makes the generated match-heavy control
12% faster, but the six real source/preset cases range from 4%
faster to 3% slower, with timings varying across pairs.
Four-way unroll regresses one curl source fixture 21%.
No native decoder change: optimizing the loop count did not
give a robust natural-workload result.
