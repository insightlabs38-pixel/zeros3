# MA4238: one verified boundary window matches 1 MiB reuse in real signed reads

Both archived histories were also restored as current in disposable
stores, making the typed target directly reachable by signed GET
without a version-addressed API. At 512 KiB, across eight ranges per
family, a single boundary carry cut raw decoder base input
7,602,176→5,767,168 B and reads 29→22 in both paths, the same result
as 1 MiB of LRU retention. The carry retained at most 262,144 B
(65,536 B with the narrower-window mode). Both large whole replays
match the previous wide LRU's raw-byte result as well.

Exact packed bytes/calls are unchanged within each carry comparison.
The smaller cache preserves the cut in upper-layer work; it is not
an I/O, total live heap or elapsed improvement. Boundary/gap/EOF
classification and failed-read invalidation checked alongside
archived and signed byte equality. A clean production candidate
still needs CPU, allocation and concurrent-retention results.
