# LR46 full-text review

Read nine primary texts in the cloud browser, then extracted their published
PDFs to verify methods, tables and limitations. [Page/hash receipts](raw/pdf-receipts.txt).
The paper dates below refer to the versions actually read. Corpus weights
remain public-source data; citations do not imply the authors tested ZeroS3.

| Source | Relevant finding and boundary |
|---|---|
| [ULPack, Nov. 27 revision](https://arxiv.org/pdf/2610.14184) | Section 3's reversible key delta, shift and exponent-conditioned length overlap strongly with native NRC in DF39. Appendix B additionally uses shared trailing zeros and up to two learned refinement bits; Appendix F separates their optimistic savings and table/setup cost. Novel comparison here is amortization at independent 4–64 KiB boundaries, not another implementation of basic exponent conditioning. |
| [NeuralZip, Oct. 7](https://arxiv.org/pdf/2610.09916) | Sections 4.4–6 reuse statistical setup/Huffman tables across compatible chunks and checkpoints. Reported throughput is after setup for the applicable lanes, so measure one-time table construction, serialized headers and drift separately. Their direct exponent-code optimization motivates an NRC codebook bank but the symbol population differs. |
| [ZipLLM, NSDI 2026](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf) | BitX uses bitwise locality and whole tensor deduplication; file reconstruction preserves reference identity and deletion may need pins or rebasing. A strong local control uses XOR as well as ordered residuals and standalone coding. This is not evidence of zero-dependency sparse-range wins. |
| [TensorDex, October SOSP revision](https://arxiv.org/pdf/2604.17104) | Tensor-specific centers can supersede file-level lineage. Fingerprints predict compressibility rather than licensing unchecked substitutions. This round does not credit reference selection or pruning benefits; compare fixed, checked compatible predictions and charge each shared setup. |
| [Approaching Shannon Bound, Jun. 14](https://arxiv.org/pdf/2606.15789) | Section 4 amortizes probability setup over independent compressed tiles. GPU decode/compute integration and entropy lower bounds are not measured storage throughput for CPU ReaderAt. It motivates separately charging small-window table setup and representing actual emitted bytes. |
| [LazyWeights, Nov. 18 revision](https://arxiv.org/pdf/2611.17108) | Bit-exact decode is relative to chosen quantized codes, not the original floating point weights; variants may be trained/quantized for compressibility. The use of shared Huffman setup and independent decode lanes is relevant; the published ASIC rate and area are not ZeroS3 figures. |
| [LoomKV, Nov. 24](https://arxiv.org/pdf/2611.32954) | Calibrated per-head codebooks separate a reusable setup from records, with raw fallback and explicit capacity cliffs. Its bytes are activity/KV state, not persistent parameters; GPU residency and request goodput do not predict a stored model archive. |
| [WEAVE, Nov. 27](https://arxiv.org/pdf/2611.36893) | A shared anchor avoids chained deltas for linear-attention state. The compressed approximate state and workload quality differ from exact model-file bytes; use as a reference-depth consideration, not a lossless weight-code comparison. |
| [BitShare, Nov. 21](https://arxiv.org/pdf/2611.28607) | Precision and sensitivity-based weight storage trades model quality for compactness. Excluded from exact-coded byte comparisons. |

The existing DF7 investigation already reports low bits near uniform in
several sources and compares native arithmetic, XOR, detached bases and
real retention. The fresh experiment pins new Pythia-14M trajectories and
the base-to-instruct SmolLM2 pair, freezes fit and withheld tensor regions,
and measures actually emitted native rANS payload sizes, not just entropy.
