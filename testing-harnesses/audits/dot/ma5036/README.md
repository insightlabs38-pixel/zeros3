# MA5036: wide-selector effect survives full SHA-256 pack IDs

The exact MA5032 guard retained all 54 cutoff/canceled-entry/ID-shape
controls under ordinary and race. Compared the same input layouts
using actual full SHA-256 hex strings and the earlier deliberate
common-prefix stress. Five samples per listed native Go selector cell.

| Full-digest descriptors / carry list / still registered | Stock | Guarded path |
|---|---:|---:|
| 4,096 / 256 / 1 | 16.1 µs | 22.8 µs |
| 4,096 / 256 / 31 | 430 µs | 433 µs |
| 4,096 / 256 / 32 | 459 µs | 193 µs |
| 4,096 / 256 / 64 | 918 µs | 162 µs |
| 16,384 / 128 / 128 | 12.78 ms | 0.608 ms |
| 65,536 / 256 / 256 | 159.45 ms | 2.34 ms |

Wide effect is not dependent on the common-prefix artifact. The
single-active case pays an extra guard scan; it saves no work and
costs roughly 7 µs in this 256-carry fixture. A future cheap check of
total retire-map cardinality could avoid that scan for a sparse
ledger, but do not add it without actual frequency and holdout
evidence. Below 4,096 descriptors the core stock loop is unchanged;
differences there are not a selected optimization.

The wide set adds temporary allocation (1,984→20,456 B at 65,536).
These are isolated native selector timings, not whole-maintenance
or signed tail latency. The physical and crash-safe reader evidence
is [MA5032](../ma5032/README.md). No widening on this evidence.
