# MA1194: partial prefetch keeps the prefix, not the warm peer

**No default change.** Tested stock, reject all for an oversized range,
admit only the prefix that fits estimated spare charge, and split the same
slots between the head and tail. Across 48 independent native stores,
3,504 signed responses and final deep verification were exact.

At 2 and 3 MiB, both partial variants kept the immediate prefix revisit
off the wire, like stock. The head/tail split also eliminated repeat total
GET bytes across all four tail lanes:

| Archive | Disk limit | Stock tail revisit + repeat bytes | Split |
|---|---:|---:|---:|
| Pingora | 2 MiB | 973,486 | 0 |
| Pingora | 3 MiB | 285,358 | 0 |
| curl | 2 MiB | 972,616 | 0 |
| curl | 3 MiB | 972,616 | 0 |

Both partial modes still removed the warm peer on the active scan, just
like stock. Later peer visits fetched 557,056 bytes (zlib) or 524,288
bytes (nginx); the reject-all mode served those visits from disk.
For example, the 2 MiB Pingora split wrote 91 slots with zero demand
or seed writes, but removed one existing file despite only 1,495,040
bytes physically left at settle. Spare estimates are not a protect-peer
admission contract. MA1196 will isolate the exact eviction trigger and
test accounting for the next-slot headroom before extending the policy.
