# MA2166: Size incumbent option arrays after typed iteration

Starting from the typed MA2161 arm, isolate sizing the position-to-component array and allocating the exact pin-span table. All 448 native measurement rows preserve complete options and component pricing under both current and recompressed policies. Both tiny and native representation controls keep the same layout.

Both changes together allocate 12.7% less on filled 64-piece graphs and 19% less on filled 4,096-piece graphs. The span table accounts for most of the gain. On fresh graphs the added savings are about 3–9%. Wide filled-graph wall time is 1.014–1.092× in the two pricing modes; lower allocation alone does not establish a throughput win. Keep these as isolated optimizations until supported by a whole plan rather than folding them into the original gain. Run the MA2161 generator first, then MA2166.
