# LR78 literature and applicability

Six complete browser-readable technical sources are recorded in raw/browser.tsv. The sources motivate the scope; the exact bounds and shortcut below are our derivations and are not claimed as results of these publications.

- [RFC 1951, §3.2.7](https://www.rfc-editor.org/rfc/rfc1951) supplies exact block framing and repeat-code rules. It grounds the integer lower bound rather than a compression ratio guess.
- [CFrame, PVLDB](https://www.vldb.org/pvldb/vol19/p440-baunsgaard.pdf) uses representation shape to reason about compressed size. Its columnar size formulas are different from tokenized LZ77; our experiment prices the existing DEFLATE stream, not a new representation.
- [OptFSST, ADMS 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_4.pdf) distinguishes small-data decompression work from broader redundancy across larger blocks. Preserve very short and 4 KiB controls separately rather than pool all relative timings.
- [The Free Lunch Has a Queue, ADMS 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_7.pdf) shows context-dependent fixed overhead and granularity. Our gates must save more than their own frequency scans even when an expensive tree exists; no accelerator is used.
- [Memory-constrained embedded compression evaluation, 2026](https://www.frontiersin.org/journals/computer-science/articles/10.3389/fcomp.2026.1925314/full) compares encoder working sets and static versus dynamic header tradeoffs. Include actual B/op and warm time, while preserving one format.
- [ClickHouse adaptive-compression RFC](https://github.com/ClickHouse/ClickHouse/issues/105404) distinguishes exact analytical sizing from scaled sample output. It is an engineering proposal, not a qualified paper. This study requires identical byte prices and original accept/reject decisions rather than approximate ranking.
