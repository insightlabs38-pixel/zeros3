# MA4596: one-copy registry insertion, not removal

An independently assembled insertion slice matched every original
ref, ordered position and complete sealed JSON, without modifying
the predecessor. Normal and race passed. Ordinary allocations
per insertion were 0.98 -> 0.43 MB at 4,096 live roots and
7.69 -> 3.42 MB at 32,768. The 64-root control was essentially
unchanged, about 6.8 KB. Existing cloning followed by insert needs
a second buffer at the wide fixture sizes.

Removal retained the same allocation at the wide size; do not
promote a removal patch from this. These measure slice operations
and do not establish full registry write time, prevalence or
network savings. MA4624 is the insertion-only clean qualification.
