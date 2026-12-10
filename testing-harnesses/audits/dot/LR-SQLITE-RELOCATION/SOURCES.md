# Primary sources
- [SQLite format, pages and B-tree layout](https://www.sqlite.org/fileformat2.html#b_tree_pages): branch pages have a rightmost pointer and a left-child pointer per cell. Leaf data and metadata are not pointers and are outside this candidate.
- [SQLite VACUUM](https://www.sqlite.org/lang_vacuum.html) and [PRAGMA incremental_vacuum](https://www.sqlite.org/pragma.html#pragma_incremental_vacuum): different maintenance operations can change page placement and layout, which must be separate experimental transitions.
- [Cross-Backup First (2026)](https://www.mdpi.com/2079-9292/15/20/4712): compare historical vs same-generation redundancy explicitly; do not convey database layouts from backup-chunk data.
- [GogetaFS (FAST 2025)](https://www.usenix.org/system/files/fast25-pan.pdf): metadata and its overhead are part of the price. Count a per-root reconstruction map and never replace full SHA-256 identity.
