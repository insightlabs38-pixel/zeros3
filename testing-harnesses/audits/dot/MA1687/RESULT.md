# MA1687 | Per-worker verified read scratch in manifest analysis

DF77/78 with the MA1681 read helper available. Keep normal reachability checks and verdicts; lend each parallel manifest-analysis worker its own stored/decoded scratch so it can reuse memory immediately after a full verdict. The worker still reads and authenticates every required manifest. No cache admission or unchecked metadata is introduced.

| Fixture | Allocated B, stock analysis → scratch | Median warm CPU |
|---|---:|---:|
| Dense current roots | 26,682,480 → 18,035,144 | 35.22 → 28.47 ms |
| Retained history | 9,248,288 → 7,580,176 | 17.46 → 12.51 ms |
| Explicitly recompressed store | 7,071,408 → 5,420,696 | 11.56 → 11.03 ms |

All 42 exact full reports and 84 signed live reads matched; live manifest identities and recorded hashes also matched before timing. These controlled fixtures used repeated logical payloads, so MA1690 separately makes payloads distinct and retains all deep verdicts to prove that no reusable bytes escape. Do not qualify the change from report counts and samples alone.
