# MA4192: retaining a live sibling removes flattening's space gain

Keep the previous object live after pruning the two earlier names.
Compare no rewrite and the exact optional latest-root rewrite used by
MA4166, then collect/repack/reopen both arms. Signed whole and six
scattered reads for **both** versions stay byte exact.

| Family | Final allocated ext4, both arms | Added pre-GC allocation | Latest codec-source bytes, stock → flat |
|---|---:|---:|---:|
| OLMo | 7,712,768 B | 1,576,960 B | 3,778,449 → 1,779,939 |
| Pythia | 7,106,560 B | 1,576,960 B | 3,705,640 → 1,807,401 |
| Smol | 7,483,392 B | 1,576,960 B | 2,699,219 → 1,365,563 |

The latest read benefit remains, but physical storage gain goes to
**zero** when the sibling stays. By contrast, MA4166 releases 20–30%
after all three preceding objects retire. This does not by itself prove
which exact records stayed live: the logical STORED-role intersection
is zero, and that role count is not a physical record inventory.
[MA4206](../ma4206/PLAN.md) expands virtual descriptors into CAS record
identity on both complete live closures to check the retention account.

Do not rebase just because one name retired, and do not confuse
source-byte reduction with a throughput or device-latency claim.

All six rows and both-object family witnesses agree ordinary/race.
