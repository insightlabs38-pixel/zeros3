# MA1313: prune memo retirement does not need a second digest slice

The apply epilogue copies every selected manifest SHA before calling
memo invalidation. Compare iterating the already-held plan with the
same immutable-map copy, deletion order, accounting and CAS behavior.
All 56 cells matched final contents and byte charge, including
duplicate digests and overlapping/disjoint warm memos.

| Selected IDs / memo | Allocated bytes, stock → candidate |
|---|---:|
| 1,024 / absent | 32,768 → 0 |
| 65,536 / absent | 2,097,152 → 0 |
| 16,384 / 8,192, overlapping | 1,311,424 → 787,136 |
| 16,384 / 8,192, disjoint | 1,311,424 → 787,136 |

The large absent-memo case did about 1.09 ms of standalone work
to copy digests before a no-op; the candidate returns immediately.
Warm cases still clone the memo and retain the same entries and
cost. This scope is the cleanup epilogue, not the whole apply or
the storage used by the memo itself. Qualify independently of
streaming through the actual online memo/prune tests.
