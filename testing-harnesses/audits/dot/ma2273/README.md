# MA2273: Defer unnecessary live-leaf path construction
Read-only stage on integrated DF82/DF83. The same lexical recursion and
filter checks build a full file path only for directories and eligible
leaves. The current mark, mtime/Epoch gate, metadata Info behavior, symlink
traversal, source of errors and deletion-budget stopping rule are unchanged
in intent. Bench uses actual 2,048-key loose store, real prune for
the expired inputs, and the exact same captured live set in both arms.
It never invokes unlink/sweep.

| Native case | Candidate count | Median paired CPU | Median paired allocation |
|--|--:|--:|--:|
| Quiet / live | 0 | 0.873× | 0.733× |
| Expired, unlimited-for-fixture | 512 | 0.919× | 0.795× |
| Same expired store, budget 32 | 32 | 0.906× | 0.933× |

Seven pairs per case, all 42 ordered candidate lists including sizes and
file identities exact. All seven quiet CPU pairs and all 21 allocation
pairs improved. Expired CPU was more mixed (4/7 and 5/7). This scope is
directory enumeration only; it does not establish whole-maintenance
speedup or reclaimed bytes. MA2274 separately tests withholding confirmed
live non-directory names from the ordered sort.
