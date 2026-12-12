# MA2150: Keep seal scratch within one full index reload

Compare scratch for entries, raw seal bytes, both, or neither at normal reopen. A pinned public zstd source store has eight actual groups with mixed-length publication histories. Seven rotating pairs per arm perform 12 store opens; all 336 cycles compare exact winner maps, older membership sets and per-group live bytes. All original objects are checked at reopen.

| Arm | Paired allocation | CPU | Wall |
| --- | ---: | ---: | ---: |
| Entry backing | 0.757× | 0.877× | 0.930× |
| Raw seal buffer | 0.931× | 0.892× | 0.945× |
| Both | 0.656× | 0.828× | 0.891× |

Both together wins all seven allocation and wall pairs, six CPU pairs. The timer includes opening and walking the comparison state; these are not cold disk or remote results. Keep scratch local to reload: a successfully loaded sealed index is consumed before recycling it. An unsealed group's live entries must not alias this memory.
