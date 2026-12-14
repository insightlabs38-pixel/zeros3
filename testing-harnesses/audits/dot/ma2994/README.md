# MA2994 · Faster queries did not clear mixed-serving gate

The DF92/93 owner, fixtures and offered load are pinned in PLAN.md.
Across six matched triples per layout all 1,728 signed byte ranges
and 72 signed reachability queries matched. Both guarded queries
selected physical order on interleaved packs; neither did on
clustered packs. See raw/compact.log and raw/result.json.

| Layout | Guarded batch CPU / stock | Guarded batch wall / stock | Guarded GET p95 / stock | A/A GET p95 |
| --- | ---: | ---: | ---: | ---: |
| Interleaved | 0.698 | 0.694 | 1.368 | 2.475 |
| Clustered | 0.745 | 0.743 | 0.277 | 1.039 |

Numbers are medians of paired ratios. Interleaved CPU and wall
improved in all six pairs, but GET p95 worsened in all six and A/A
itself was very noisy. Clustered has substantial overlap imbalance
between arms. Neither lane proves a portable serving-tail effect.
The interleaved p95 misses the predeclared 1.05 ceiling. Do not
run MA2995 or add guarded order to the preferred MA2989 portfolio.
MA2993 remains available as a correctness-qualified standalone
experiment, not a default. No objects, formats, or proof rules change.
