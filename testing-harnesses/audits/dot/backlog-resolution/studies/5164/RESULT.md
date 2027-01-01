# Exact serialized catalogue-only archive reference
Exact DF251 (Go 1.27.5), native test exit 0, 56.62 s. Six actual native standalone archive images (LZMA and gzip, SQLite base and settled, typed-vector) were fully verified, reduced to a serialized catalogue/content carrier, read back and reconstructed with the canonical native streaming map builders. Exact native root, record bytes, content and digest verified; corruption and truncation controls passed.

| Corpus | Encoding | Native archive B | Carrier B | Omitted stored native nodes B |
|---|---|---:|---:|---:|
| SQLite base, 16,000 rows | LZMA | 3,729,408 | 2,071,903 | 1,558,529 |
| SQLite base | gzip | 4,400,128 | 2,406,775 | 1,894,249 |
| SQLite settled, 16,153 rows | LZMA | 3,766,784 | 2,092,226 | 1,574,497 |
| SQLite settled | gzip | 4,443,648 | 2,430,608 | 1,913,317 |
| Typed vector, 4,112 rows | LZMA | 1,416,192 | 843,653 | 523,478 |
| Typed vector | gzip | 1,663,488 | 1,002,158 | 612,386 |

Actual 39.8–45.3% reduction including carrier framing, not a compression estimate. SQLite inline content requires no separate physical content chunks; typed vector retains actual content and index. The current carrier is experimental, not a supported archive format. Production must preserve exact root reconstruction, independent physical member checks, compatibility, bounded memory and archive verification, with old readers rejecting unsupported framing. No accepted production patch/count.
