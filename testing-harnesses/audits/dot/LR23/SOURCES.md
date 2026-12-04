# LR23 | Exact local matching and bounded search

Six original full papers were obtained. Five were observed as real PDF downloads in the cloud browser. The original ESA publisher copy was obtained separately after its author-hosted PDF failed in the browser. This is not a claim that every academic site permits access.

| Full primary source | Method examined | Transfer decision for ZeroS3 |
|---|---|---|
| [Ellert and Nalbach, Practical and Space-Efficient LZ77 and LZ Pre-Compression, ALENEX 2027 preprint v2](https://arxiv.org/pdf/2609.30193v2) | §§3–5 and Appendix B: synchronizing samples with τ=512; approximation and exact construction separated; sampled prefix/suffix interval structures and local-source check. Exact vs approximation and one-thread vs many-thread standings differ. | Their objective is unrestricted factor count, not retention of an adaptive rank list. The entire 258-byte local search usually lies below their sample spacing. Use the local/long split as a test prompt, not to build a suffix array on every unit. |
| [Dinklage, Efficient Large-Scale Text Precompression, SEA 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol371-sea2026/LIPIcs.SEA.2026.16/LIPIcs.SEA.2026.16.pdf) | §§3–5: prefix-free parse, sparse meta-symbol suffix order, exact conversion and extension of found phrases, compare direct plaintext access to dictionary traversal and record I/O vs RAM. | Random access to already verified bounded plaintext and preserving exact same candidate set matter more than their global approximation ratio. Multi-gigabyte data and parallel pipeline claims do not port to 16 KiB restart units. |
| [Dinklage et al., Practical Performance of Space Efficient LCE Structures, ESA 2020](https://drops.dagstuhl.de/storage/00lipics/lipics-vol173-esa2020/LIPIcs.ESA.2020.39/LIPIcs.ESA.2020.39.pdf) | §§4.2, 5.2 and 6: correct engineering baseline uses word-wide direct comparison; length-stratified timings; conditioned first scan and suffix structures only pay at a meaningful scale. | Stock ZeroS3 already scans two 8-byte words at a time. Published fast short-query region covers most of our 0–258-byte cap. Test hoisting the repeated query word and retaining direct comparison, not probabilistic equality or a bulk index. |
| [Köppl and Kucherov, Near-Real-Time Solutions for Online String Problems, CPM 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol369-cpm2026/LIPIcs.CPM.2026.2/LIPIcs.CPM.2026.2.pdf) | §§2–5: Weiner links with worst-case updates, conversions between longest repeating suffix and longest previous factor including delayed endings, online LZ outputs derived from prefix progress. | Preserving known matching extent across related positions is promising, but the online single optimum cannot supply ZeroS3's historical traced candidate order/charge. Use only a same-distance cache of exact prior mismatch/known lower bound; never change list membership. |
| [Albert, Longest Common Extension in Parallel Constant Time, CPM 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol369-cpm2026/LIPIcs.CPM.2026.20/LIPIcs.CPM.2026.20.pdf) | §§2–6: hierarchical synchronizing sets, reduction through exact equality/prefix queries, parallel CRCW assumptions and staggered updates. | Explicit no-port control: the model and mutations are different. Our immutable bounded spans need a fixed-size exact fast path or reusable overlap, not a dynamic parallel index. |
| [Wu, Lempel–Ziv Parsing with Match-Length-Dependent Windows, 2026 v2](https://arxiv.org/pdf/2610.06530v2) | §IV threshold separation, bounded-candidate accounting and §V transfer/universality. A match length affects admissible history; missing a long eligible match changes the output parsing. | Do not inherit its window heuristic. ZeroS3's old hash-bucket order, length cap, work charge, retained per-distance candidates and lazy context are wire obligations. Improving comparison work while retaining those values differs from publishing a different predictor profile. |

## Access limits and independent references

- Chanda et al. DCC 2026 [publisher page](https://ieeexplore.ieee.org/abstract/document/11510390) is a one-page conference publication record; [author method deck](https://files.futurememorystorage.com/proceedings/2025/20250807_DCTR-301-1_PChanda.pdf) was indexed but timed out in the cloud browser and terminal. Not counted as a full method read or used to authorize pruning.
- Ye et al. DCC 2025 [LZHV](https://ieeexplore.ieee.org/abstract/document/10992474) was available only at abstract depth in this pass. No quantitative transfer from it. Microsoft [preflate-rs](https://github.com/microsoft/preflate-rs) is a useful independent implementation and reference for exact compressed decision recoding, not a research paper or evidence that pruning is safe here.
- Stock DF10 already studied chronological dense hash buckets and an auxiliary exact-prefix list with skipped ordinal/work bounds. The latter lost on every development history. This unit preserves every ordinal and original precise charge while only reducing how often the same query bytes, frontier byte or known prefix are computed.

## Local verified PDF SHA-256

```text
ec40e7358a0f0567bd09d77fd45b23453eb4c758e6624b3711393003ce87eca2  dinklage.pdf
4aebe874f70ea44aef5e8a5e474545ea7602588aa42717bc00fcc90651613c29  dynamic.pdf
ee4bceb0b60672006679085fcdfc9afc8e82620b566eb74240e8d191f80b8186  ellert.pdf
49314ad0a39ce081c1594431258768bc71e259efe1fe59107d8cbb73dda5ce87  online.pdf
7ea240de758243e91cd9792aa2cbfd9b83ef7eb031be186682a66597f5b2dbe3  practical-dagstuhl.pdf
e63cfb729ab453281fdfd6f2dbba86e91e4e803de09d0b6f765274b613059ff9  wu.pdf
```
