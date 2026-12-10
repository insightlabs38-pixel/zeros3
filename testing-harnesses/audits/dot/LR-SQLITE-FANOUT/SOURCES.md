# Primary sources
- [SQLite file format and pages](https://www.sqlite.org/fileformat2.html#pages): original page size remains fixed within each database file; the grouping here is a ZeroS3 representation layer, not a different SQLite page format.
- [TreePass (FAST 2027 prepublication)](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yang.pdf) distinguishes per-page history from logical subtree behavior. Do not conflate our fixed physical grouping with their dynamic cache manager.
- [PolarStore (FAST 2026), §§3.2–3.3](https://www.usenix.org/system/files/fast26-hu.pdf) motivates independently pricing point-access granularity and compression metadata. No hardware-assistance claim or imported storage layout.
- [GogetaFS (FAST 2025)](https://www.usenix.org/system/files/fast25-pan.pdf) motivates accounting for digest/reference metadata, including when the bulk of the data is unchanged.
- [The Price of Random Access (2026 preprint)](https://arxiv.org/abs/2609.16731) illustrates competing access granularity and representation overhead. Our exact replay and costs use only ZeroS3's own native recipe, not its formats or measurements.
