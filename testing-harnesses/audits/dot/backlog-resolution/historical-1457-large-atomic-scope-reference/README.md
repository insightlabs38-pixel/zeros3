Targeted prior #293 reference with scopeBatch raised only in the fixture. Split/txn passed all four focused tests. J2 actual atomic profile succeeded for 2,048 keys, 1,820 current roots, 6,079 histories, 4,843,518 journal bytes and 26 frames; true 1,024-key cut cases passed old empty and new 910 current/3,039 histories. However J2 ordinary fallback after imposing low transaction rows failed group bounds because naive scopeBatch enlargement exceeds native J2 raw append bounds. No new acceptance. Successor 1465 retains original fallback batching and attempts larger atomic only within bounded actual transaction constraints.


Exact original historical artifact sha256: d8a4aa20684bb65568bcabdd15c3b9f93a67f056730110a46556747d2ecd5507. Independent study or checkpoint; not a cumulative patch.
