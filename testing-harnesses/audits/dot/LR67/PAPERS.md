# LR67 primary-source access and transfer

Full paper content rendered in the Dot cloud browser for all six rows, not merely metadata. Downloaded source bytes are recorded by digest in raw/papers.tsv. The PDFs are 17, 11, 17, 18 and 18 pages respectively; the Pithos full HTML was readable from architecture through discussion. One different author mirror produced HTTP/2 failure and is not counted. None of these observations establish service-wide bot or subscription behavior.

| Primary source | What transfers to this CLR experiment | What does not |
|---|---|---|
| [XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf) | Account separately for duplicate objects, references and liveness; price pruned survivors as well as append. | Consensus and distributed ordering are not tested by a local pack. |
| [LayoutBench, July 2026](https://arxiv.org/pdf/2607.28880) | Separate layout quality, physical overfetch and operating cost; don't treat locality as a proxy for all three. | Its workload and performance numbers do not carry over to managed binaries. |
| [CDC comparative benchmark, October 2026](https://arxiv.org/pdf/2610.13704) | Characterize redundancy under real workload shifts; keep cell-wise results rather than an aggregate alone. | Changing CDC masks is not part of this experiment. |
| [GoGetaFS, FAST 2025](https://www.usenix.org/system/files/fast25-pan.pdf) | Charge and retrieve actual index and metadata representations, not abstract payload byte estimates. | File-system metadata partitioning itself is not an output format here. |
| [Vectorized SeqCDC, TPDS 2026](https://cs.uwaterloo.ca/~alkiswan/papers/Vectorized_SeqCDC_TPDS_2026.pdf) | Evaluate unit costs and retained redundancy independently. Keep current representation fixed for the packing experiment. | The paper's SIMD path is not proposed for CLR components. |
| [Pithos, August 2026](https://pmc.ncbi.nlm.nih.gov/articles/PMC13526446/) | Compare append-only version directories and indexed compression blocks while explicitly measuring small-access overfetch. | Its scientific datasets, access patterns and package defaults do not justify a ZeroS3 default. |
