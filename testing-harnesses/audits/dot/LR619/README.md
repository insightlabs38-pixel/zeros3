# LR619: Keep region discovery changes separate from ranking policy

[Near-Duplicate Text Alignment under Weighted Jaccard Similarity
(PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p1600-deng.pdf)
uses consistent weighted sampling to find regions rather than relying
only on whole text overlap. It motivates localized controls and
counting the size of the actual searchable structure. Byte savings
from storage delta programs are not weighted Jaccard; do not
replace the matcher, CDC share pricing, or ranking objective on
the strength of these text results.

[Cross-Backup First (2026 journal article)](https://www.mdpi.com/2079-9292/15/20/4712)
separates preferring prior backups from delaying indexing entirely.
Its evidence is chunk-level backup, measured on WEB and SVN, not
a reason to exclude same-cohort candidates in the object planner.
A future comparison should preserve newest roots, use the exact
encoder with equal candidate budgets, keep a later-history
holdout, and charge local range reads after survivor pruning.

[MA1947](../MA1947/) first removes scratch without changing
fingerprint layout, ranking or format. [MA1948](../MA1948/) keeps
extraction exact under single-part and streaming lifetimes.
[MA1949](../MA1949/) preserves cache-key bytes even when avoiding
most duplicate serialization. Its small and unequal-vector lanes
remain single-preimage controls.
