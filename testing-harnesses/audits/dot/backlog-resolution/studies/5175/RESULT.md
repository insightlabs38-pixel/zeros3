# Actual native compact archive integration reference
Exact DF251 test-only candidate with internal mode, native normal reference exit0 (157.13s). Full native archive layout, verify, ordinary archive import, exact ordered records, repeat import, spool cleanup, mixed legacy/compact view and unchanged ordinary archive bytes. Both codecs on four actual cases:

| Corpus | Codec | Legacy B | Compact B | Derived node bytes | Nodes |
|---|---|---:|---:|---:|---:|
| SQLite base16,000 | LZMA | 3,728,896 | 2,106,368 | 5,761,243 | 1,519 |
| SQLite base | gzip | 4,400,128 | 2,441,728 | 5,761,243 | 1,519 |
| SQLite settled16,153 | LZMA | 3,766,784 | 2,126,848 | 5,819,328 | 1,530 |
| SQLite settled | gzip | 4,443,648 | 2,465,280 | 5,819,328 | 1,530 |
| Typed vector4,112 | LZMA | 1,415,680 | 877,568 | 1,333,176 | 332 |
| Typed vector | gzip | 1,663,488 | 1,036,800 | 1,333,176 | 332 |
| Empty both | both | 34,816 | 34,816 | 0 | 0 |

Actual nonempty 37.7–44.5% archive savings. Compact writer generally reduced elapsed under these single (contended) observations (LZMA SQLite base24.84→19.23s), but full open reconstructs native nodes to temporary disk and verifies chunked values, so not a random-read performance claim. Native compact verified imports exact, existing root commitments preserved. 5184 evolves same coherent feature with CLI, strict geometry/canonical content coverage, cleanup, bundled Python and old reader/repair/transfer qualification, still separate exact owner patch. No acceptance until all independent gates.
