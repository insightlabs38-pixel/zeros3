# DF254: vector indexes built in parts beside the one that answers, and kept up without being built again (section 16zz16)

Contributor slot 3 of DF252-DF255; DF255 integrates and runs the gates. Pin research/next 7498f738 (DF248-DF251), engine blob c6317f4a. Candidate: zeros3.go blob a4a6ff24, tests ca916502.
Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Not run here: fast, authority. Used: DiskANN's merged Vamana, FreshDiskANN (Algorithm 4, StreamingMerge), OdinANN (3.2, 3.4), FoundationDB's online index builds.

## Gap and choice
On the pin (16zz11) a build is one piece of work in memory, over 4 GB refused, begun again when cut; dead rows stay in the graph until a quarter is dead, and then everything is built anew while the refresh waits.
Compared on real vectors before the engine was written (raw/parts.txt):
- **One graph, or graphs of parts merged**: with four parts recall at effort 80 is at most 0.009 below that of one graph on five sets, with sixteen small ones up to 0.04 (NYTimes). So parts are as large as memory allows, not as many as there are cores.
- **Borders**: a row also goes to a second part if that is within 1.1 of the nearest (squared). 1.2 costs a tenth to a quarter more time and finds at most 0.002 more at effort 80; always costs more still. Chosen on SIFT and GloVe; NYTimes, lastfm and OpenAI are held out and agree.
- **Slots used again (FreshDiskANN, OdinANN), or pages packed**: here a page is an immutable chunk. By calculation a row of 150 bytes put into a free slot rewrites 16 KB, a packing at a quarter dead some 600 bytes a row. Taken: packing.

## What was built
- **Builds in parts** above 512 MiB by estimate: sample, sorted runs by part, numbering, a graph a part, merge, join, publication. Each step is a generation; the same pages come out on one core, after cuts at any step, by one call a step.
- **Beside the index that answers**: what is staged is more keys of its own generations, so refreshes, transactions, old readers and exports go on. A build reads only the source generation that its manifest names; that gone, it begins anew.
  Done, it is brought to the newest generation by the difference. `Steps` bounds a call (`zeros3 vectors index-refresh -steps N`, `-abandon`; status says `building`). Staged pages that are not what the steps left end the build, not the index.
- **Repair**: neighbours of the dead take their place, links both ways, heirs for dead twins, entries moved and kept few. **Packing** at a quarter dead: numbers anew by place, no build. A build is due only at twice the rows.
- **A refresh that is cut** goes on from the last complete generation. On the pin that was a build.
- **Found in the pin's search**: rows that wait in the tail filled the beam before the walk began. With fewer entries recall at effort 40 fell from 0.97 to 0.64 whenever a tail waited. The walk goes first now.

## Results
100,000 rows, 100 generations, 1000 rows out and 1000 in each (raw/churn.txt, blob f376d59a: a later change is in `join` of a build alone); effort 80; "anew" is an index built on the last rows:
| trace | refreshes together, pin / here | longest | p90 | written | recall@10 and vertices compared at generation 96: pin, here; anew at 100 |
|---|---|---|---|---|---|
| SIFT, by chance | 74 / **59 s** | 18.9 / **3.7 s** | **0.75** / 2.7 s | 446 / 422 MB | .996 with 2336, .995 with 1973; .992 with 1827 |
| NYTimes, shifting | 124 / **97 s** | 33.8 / **5.4 s** | **1.2** / 3.8 s | 532 / 486 MB | .826 with 2367, .803 with 1966; .787 with 1887 |
| GloVe, rows that return | 87 / **56 s** | 24.0 / **3.0 s** | **0.8** / 2.4 s | 430 / 450 MB | .847 with 2235, .834 with 2190; .845 with 2106 |

SIFT, 1,000,000 x 128, through the store (raw/build.txt):
| | time | longest without a durable step | heap, GOGC 100 / 20 | written | recall at 80 / 160 |
|---|---|---|---|---|---|
| one graph | 386, 393 s | 391 s | 1323 / 888 MB | 214 MB | .981 / .992 |
| parts of 300 MiB | 315, 374 s | 96 s | 1144 / **481 MB** | 585 MB | .975 / .990 |
| parts of 100 MiB | 399 s | 42 s | - / 373 MB | 582 MB | .970 / .992 |

## Negatives and limits
- **Parts are not faster in general**: 1.5 to 1.9 times the time of one graph on GloVe, NYTimes and OpenAI. They buy memory, resumption and an index that stays. They write 2.7 times as much. With Go's default collector the peak falls by a seventh only.
- **One refresh in ten is dearer** than on the pin: repairs take 2 to 5 s at 100,000 rows. At the same effort an index with its dead left in finds up to 0.023 more, for more work; repaired, GloVe ended 0.011 below one built anew.
- Before the repair worked, 20 generations of cut links looked well (0.998 at effort 80): a planted defect, not recall, is what tells. Asking the neighbours of live neighbours too took eight times as long and found less on GloVe.
- Bounded are steps of a build in parts. A build under 512 MiB is one piece; refreshes, repairs and packings hold the whole graph in memory. Rows that are (nearly) equal cannot be divided: a part over 4 GB is refused.
- A plain refresh ends a build that was begun by steps: who wants it cheap gives `Steps`. Publication is done over if it is cut. Rebuilt indexes larger than the threshold are other graphs than the pin's.
- Not measured: above 1M rows, cold stores, more than one machine. Reading the rows of an answer got 1 to 3 ms slower over the generations on both engines: blocks of the source, not the index.

## Proof
7 tests and a fuzz target, 18 existing tests of the changed paths, both modes, 75 s (raw/tests.txt); race. 26 of 26 planted defects caught; 11 of the first 27 were missed, the tests were extended, and two that other checks hide dropped (raw/defects.txt).
The pin's engine opens, checks, refreshes and rebuilds what this one left, also with a build beside it.
