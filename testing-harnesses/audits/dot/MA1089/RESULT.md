# MA1089: native producer stripe and V2 allocation attribution

Three real PyArrow-produced archives, 45 rotated encode/reconstruct repetitions, 108/108/144 logical pages and zero opaque chunks. All physical component IDs and order, recipe bytes, reconstruction hashes, and component/page fetch receipts matched. The independent holdout came from the MA863 typed table rather than the synthetic sequence used for the two wide cases.

Specialized stripes did not reproduce the strong pure microbenchmark gain consistently across full archive construction/replay. They did not reduce allocations. Hold that patch. The single V2 output join independently and consistently reduced whole replay allocation by **5.4%** on wide V2 Snappy and **2.7%** on the typed V2 holdout, with **no change on V1**. CPU was mixed; no throughput claim. Proceed only with the small V2 allocation patch in MA1093.
