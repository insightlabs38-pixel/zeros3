# MA2981 · Discovery gain did not carry through quiet scheduled maintenance

Matched complete native scheduled maintenance on a cloned
6,000-object DF92 authority-backed fixture, using the pinned
upstream body-seeding helper. Four interleaved triples, exact
A/A, graph/inventory/count parity and 144 exact signed ranges.
The phases after history pruning actually deleted no files:
treat that row as **post-prune quiet**, not a reclamation test.

| Phase | Prefix CPU / elapsed | A/A CPU / elapsed | Prefix allocation |
|---|---:|---:|---:|
| First full pass | 1.018× / 1.044× | 0.953× / 0.989× | 0.966× |
| Three quiet passes | 1.182× / 1.162× | 1.001× / 0.991× | 0.971× |
| Post-prune | 0.992× / 1.023× | 1.037× / 1.027× | 0.974× |

Quiet CPU and wall were worse in three of four pairs despite
lower cumulative allocation. This is a complete-pass control
contradicting the smaller physical-discovery timing; do not
promote the path optimization as a default on the component
result alone. Reproduce with `bash ma2981/run.sh`.
A follow-up should attribute the time to listing versus mark
and require actual reclaimed files, not just a phase name.
