# LR838 · Static restore-session key geometry

[Two-level massive string dictionaries (2025)](https://doi.org/10.1016/j.is.2024.102490) separates block-wise key storage from a Patricia directory for indexes larger than memory.
[Accelerating string search (2026)](https://doi.org/10.1016/j.sysarc.2026.103805) measures the cache and branch costs of variable-length key search.
[Incongruity-Sensitive Access (ESA 2026)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol388-esa2026/html/LIPIcs.ESA.2026.125/LIPIcs.ESA.2026.125.html) gives a theoretical warning against assuming compression is free for random access.
ZeroS3's restore index is much smaller and lives only for a session. Start with directly addressed offsets, not a trie or a new format.

The byte model reconstructed all 9,724 archive rows across native and mixed-root lanes, plus 40,000 long-key controls. Flat keys with u32 offsets and fixed-width UUIDs cost 23–26% less than current charged bytes on the archives. A global prefix helps only the native archive names. 32-row prefixing removes another 4–5 KB on mixed roots and 26–30 KB beyond the global prefix on native names, before Go allocator overhead. These are modeled bytes, not measured resident memory or time. Prioritize the flat arm; consider prefixing only after measuring lookup and open cost.

Reproduce from the repository audit folder: `python3 lr838/model.py lr803/fixture/*.tar.gz`. SHA-256 of each release input is in the receipt.
