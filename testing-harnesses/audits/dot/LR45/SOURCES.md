# LR45 full-text research notes

Four query rounds covered base-read amplification and fragmented restore in
deduplication, exact LCE on repetitive data, disk/page locality, and recent
suffixient-index construction. Read the linked full bodies, not only abstracts.
The five main PDFs were opened in the cloud browser; three follow-on texts
were read from official public PDFs after web discovery. Extraction paths used
the primary URLs; [the receipts](raw/pdf-receipts.txt) keep page counts and hashes.
We do not redistribute the papers. Exact geometric score bounds and small
cache experiments below are ZeroS3 adaptations, not reproductions of reported
paper speedups.

| Primary source | What transfers, and what does not |
|---|---|
| [Cenzato et al., Suffixient Arrays (Sep 2026)](https://pmc.ncbi.nlm.nih.gov/articles/PMC13569561/) | Sections on single-match/MEM search and evaluation separate lookup structure from the random-access oracle. Co-lexicographic representatives remove repeated search, but ordinary one-occurrence queries do not preserve all old offset choices, score penalties or tie order. Full suffixient replacement is not a fair same-record patch. Their fastest term comes from a narrowly defined workload/oracle, not object-backed ranges. |
| [Olivares and Navarro, Practical Linear-Time Computation (Aug 2026 revision)](https://arxiv.org/pdf/2606.31034) | Linear one-pass construction consumes existing index structures. Figures 1–2 show construction memory still multiple bytes per input byte even on their natural-language/code trials; e.g. about 2.4 GB for 211 MB of sources. First establish playback savings before building another full input index. |
| [Bonizzoni et al., Constructing Suffixient Arrays Revisited (CPM 2026)](https://arxiv.org/pdf/2605.04258) | Improves construction's dependence on alphabet runs with one linear scan given the SA/LCP/BWT inputs. It does not remove build or random-access costs for those prerequisites. |
| [Bonizzoni et al., Online Repeating Suffix and Suffixient Sets (Jul 2026)](https://arxiv.org/pdf/2607.05004) | The online construction improves compressed-space tradeoffs but still pays input-sized terms and polylogarithmic updates. Its deterministic worst-case peak lower bound is for its stated online outputs, not for ZeroS3's sampled matcher. Interesting for append-only text, not today's bounded candidate slice. |
| [Cenzato et al., Compressing Suffix Trees by Path Decompositions (ICALP 2026)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol374-icalp2026/html/LIPIcs.ICALP.2026.24/LIPIcs.ICALP.2026.24.html) | Section 2.4 explicitly picks leftmost or rightmost occurrence by order-preserving path decomposition. That distinction matters: stock ZeroS3 first-wins under its table order and offset locality scoring is not global leftmost. Their three-input preliminary count comparisons do not price proof-side I/O. |
| [Longest Common Extension of a Dynamic String in Parallel Constant Time (CPM 2026)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol369-cpm2026/html/LIPIcs.CPM.2026.20/LIPIcs.CPM.2026.20.html) | Synchronizing sets and chunk equivalence motivate narrowly scoped exact witnesses. Its common CRCW PRAM and polynomial-in-size processor count are not realistic cold ReaderAt speedups on two cores. |
| [Hardness of Frequency-Related Queries on Compressed Strings (ESA 2026)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol388-esa2026/html/LIPIcs.ESA.2026.143/LIPIcs.ESA.2026.143.html) | Differentiates simple exact location/extension from more costly occurrence-statistics queries on compressed strings under its models. Avoid making online global repeat counts a requirement of the bounded matcher. It is not a lower bound for this encoder. |
| [Cross-Backup First (Oct 2026)](https://www.mdpi.com/2079-9292/15/20/4712) | Distinguishes intra- and cross-backup candidate quality. Section 4 measures compression and backup throughput over versioned histories; it does not establish serving gains. Supports maintaining authentic revision holdouts and reporting candidate reordering separately from exact same-wire optimization. |
| [LoopDelta extended study (Nov 2025)](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf) | Sections 4.3 and 6.2.3 distinguish anticipated restore-cache hits from adding base dependencies. Table 3 shows no broad boost without rewriting except the WEB case. Separate a cache-policy result from pruning proven-losing candidate reads, and measure without cache wins too. |
| [ParaSync (FAST 2026)](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf) | Sections 3 and 5 separate pipeline parallelism, checksums and resource overhead. Borrow worker/operation partition ablations, not distributed speedup numbers. This unit's verification and same-output constraints are stronger than checking equivalent network bytes. |
| [SkySync (FAST 2026)](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf) | Sections 3.2–3.4 reuse existing storage checksums and explicitly negotiate boundary compatibility. We reuse exact signed-off chunk descriptors, not combined CRCs, and test page-spanning structural equality separately from same-chunk reuse. The paper optimizes sync CPU; our outcome is logical encoder I/O. |
| [Kucherov and Nekrich, Real-Time String Indexing (Nov 10, 2026)](https://arxiv.org/pdf/2611.13950) | Theorem 1 gives high-probability constant update time with linear words, and output-sensitive exact matches in a word-RAM model. Its dynamic dictionaries do not supply the bounded-space/random-page cost needed here; do not replace the windowed branch from this result. |
| [Shibata and Bannai, Smallest SESs and BMSs (Nov 12, 2026)](https://arxiv.org/pdf/2611.16164) | The exact and approximation algorithms price minimal combinatorial representations, not cold authenticated reads. The exponential regimes are useful for tiny lower-bound oracles only. Our local run merges preserve existing record bytes rather than claiming better global compression. |

**First test:** a candidate's best possible forward and backward spans are
limited by file/object bounds, target/frame bounds and the known penalty. With
strict winner replacement, a candidate whose upper score cannot strictly beat
the winner need not read its source at all. A second test checks the now-known
forward length before fetching backward pages. No witness from an unchecked
hash alone can establish equivalence; selected COPY bytes remain verified.
