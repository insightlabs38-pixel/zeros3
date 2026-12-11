# MA1202: same-bundle aligned page union cuts actual GET counts

**Advance aligned union, not the full-gap join.** Six alternating
pairs per scope on the pinned curl, Pingora and held-out SQLite
archives. 324 signed replies exact, no unrelated unbundled groups.
Cold disk cache disabled to observe origin bytes; repeat restarts
left the existing local prefix unchanged.

| Bundled scope | Stock median GETs | Aligned union | Actual bytes in both |
|---|---:|---:|---:|
| curl whole | 11.5 | 4 | 3,821,461 |
| Pingora whole | 7 | 1 | 2,843,316 |
| SQLite whole | 7 | 1 | 2,955,439 |
| curl interior | 3 | 2 | 819,200 |
| Pingora interior | 4 | 4 | 901,120 |
| SQLite interior | 4 | 4 | 884,736 |

No bundled aligned-union pair increased actual GETs or wire bytes. The full-gap
alternative removed another GET from Pingora's interior but fetched
229,376 extra bytes in every pair; it is not selected. GET counts
do not establish first-byte/stream-completion latency or behavior near
the global ahead budget. MA1205 tests two controlled I/O concurrency
widths with fixed setup delay and no change to verification.
