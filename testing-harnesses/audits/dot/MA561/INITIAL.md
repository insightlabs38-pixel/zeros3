# MA561: the second manifest map is unnecessary for native deep Verify

Exact isolated source 89a4fa0f24b7d54b09aca0c5baefcac48f9475645152c4fdb18f675eddf52908 on MA555. The reserved distinct manifest vector replaces a duplicate UUID map and a later sorted key vector without changing order, issue aggregation, or proof. Each root still retains whatever independent authority its lookup used; current/history/snapshot multiplicity is not collapsed for validation.

432 exact native Verify calls, plus prior exact whole/fresh failure tests. Both copies of each sealed namespace use the same physical base. The actual snapshot lanes add 12,930 / 1,500 root occurrences for curl and nginx, without changing distinct valid manifests.

| Fixture | Distinct accepted UUIDs | Complete Verify allocated B saved | B saved per distinct UUID |
|---|---:|---:|---:|
| curl | 11,494 | 1,054,839 | 91.8 |
| curl + three snapshots | 11,494 | 1,055,048 | 91.8 |
| nginx | 1,334 | 81,633 | 61.2 |
| nginx + three snapshots | 1,334 | 81,667 | 61.2 |

Savings occur without replacing any hash, diagnostic, or ownership decision. Timings were mixed unpinned, including one curl no-snapshot mirror about 11.5% worse than its alias. Repeat under both pins and, if supported, compose with the actual selected proof code rather than stacking an untested overlap. Total allocation reduction ~0.9–2.3%; not a claim about retained bytes, hypothetical million-object scaling or cold wall performance. [Summary](summary.tsv), [raw](first-receipts.log.gz.b64).
