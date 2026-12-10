# MA824: exact read-ahead cap clears the gate after MA818
Rebased **only the experimental read-ahead controls** onto the exact stamped [MA818](../MA818/RESULT.md) engine. Two independent encoded corpus families, three processes, seven matched rounds each. Bytes and non-plaintext codec counters reproduced unchanged. The exact ending-block cap (mode 1) versus this new incumbent:

| range | CPU median | Allocated bytes | CPU wins |
|---|---:|---:|---:|
| Reach level 19 early | 0.663× | 0.881× | 19/21 |
| Text level 19 early | 0.759× | 0.813× | 17/21 |
| Reach level 19 crossing | 0.972× | 0.941× | 12/21 |
| Text level 19 crossing | 0.964× | 1.000× | 15/21 |

Other late/control CPU medians 0.826–1.042×; the small store-cache-purged Text case was 1.042× CPU (9/21 improved), not a generalized win. The earlier *bare-DF63* reach early CPU regression does not predict this stacked path. 64/128 KiB floors were not better overall and gave less bounded source read reduction. CPU profiles are short diagnostic samples, not an alternative latency result. Qualify **only exact-ending mode after MA818** in [MA827](../MA827/PLAN.md), not the standalone unstacked variant. [Underlying source counters](raw/scope-summary.tsv), [original matrix](raw/matrix.log), [repeat 1](raw/repeat-1.log), [repeat 2](raw/repeat-2.log).
