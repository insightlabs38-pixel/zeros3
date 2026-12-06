# LR77 literature transfer: separate file batching from CPU batching

All six primary PDFs were opened in full and recorded in raw/browser.tsv. The ADMS workshop PDF was also checked in the publisher's indexed text.

- [The Free Lunch Has a Queue, VLDB ADMS 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_7.pdf): block granularity, dispatch cost, and submission saturation determine which path helps. The native study gates by compressed logical bytes and compares static versus dynamic ownership. It does not use the paper's accelerators.
- [HATS, FAST 2026](https://www.usenix.org/system/files/fast26-ren.pdf): scheduling foreground and competing work needs headroom, not just isolated throughput. Separate phase completion from point latency under multiple wide readers.
- [Sandook, NSDI 2026](https://www.usenix.org/system/files/nsdi26-chaudhry.pdf): subcomponents can saturate at different levels. Repeat with a file-delay control; not a claim about SSD behavior.
- [PolarStore, FAST 2026](https://www.usenix.org/system/files/conf%C3%A9rence/fast26/fast26spring-prepub_hu.pdf): placement of compression work changes the CPU/I/O tradeoff. Here the file format and codec decisions are frozen while work assignment changes.
- [The Price of Random Access, 2026 preprint](https://borowiecki.dev/pdf/2609.16731): isolated and batched decompression are not interchangeable. Explicitly retain small range probes alongside bulk work.
- [Gutenberg, November 2026 revision](https://arxiv.org/pdf/2609.06691): scheduling against headroom can protect a tail objective. The lab pressure check is a deliberately weak observation of active demand, not the paper's near-data platform, runtime, or deadline model.
