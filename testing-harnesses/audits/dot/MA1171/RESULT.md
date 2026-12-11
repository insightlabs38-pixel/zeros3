# MA1171: independent release budget sweep

**Decision: take 256 KiB to clean serial-only qualification; do not
recommend 512 KiB or parallel.** Pinned official zlib 1.4 and SQLite
3.55.0 source distributions plus the existing curl larger-path control.
The existing 35% screen, output choices, pack write counters and final
pack IDs matched across all 72 arms. All 144 signed checks and deep
verifications passed. Reported memory charge is a bounded estimate.

| Fixture | CPU median, 64 / 256 / 512 KiB | 256 KiB pairs faster | 256 KiB allocation |
|---|---|---:|---:|
| zlib | 0.958 / 0.873 / 0.799× | 6/6 | 1.016× |
| SQLite | 0.970 / 0.929 / 0.901× | 5/6 | 1.007× |
| curl | 0.832 / 0.795 / 0.950× | 5/6 | 1.005× |

The 256 KiB memo reused 0.95, 0.89 and 1.22 MB of logical encoding
respectively; charges were 241, 258 and 249 KB. SQLite's and curl's timing
ranges crossed parity, and larger budgets were not monotonic in curl.
No cross-machine estimate. Capture only already-compressed probe payloads
from accepted packs; source verification and objective are unchanged.
No default or parallel recommendation. The initial test compile failed
on an unused import; it produced no measurement and is retained.

Publisher fingerprints: [zlib](https://zlib.net/) SHA-256
`02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584`;
[SQLite](https://sqlite.org/download.html) SHA3-256
`21ba795069fe2197759d1622c281c299e1953c6640c327bc5604e2b0a8367a27`.
