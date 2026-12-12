# MA2227: Remove read and allocation duplication during index construction

Actual raw packs, actual DEFLATE blocked pack plus dictionary, actual cold LZRC pack plus dictionary. Test three physical offsets per pack. Match 1,176 serialized read indexes byte-for-byte against stock. Independently toggle (1) direct output append and validation without materialized arrays, and (2) reuse of the block count read during the dictionary prepass, which can be skipped entirely without a dictionary. Full raw hash, pack proof and block table validation remain intact.

| Pack path | ReadAt calls, stock → combined | Paired allocation ratio | Paired wall ratio |
|---|---:|---:|---:|
| Raw, 12 packs | 1,755 → 1,755 | 1.000 | 0.990 |
| Blocked DEFLATE | 996 → 732 | 0.786 | 0.996 |
| Cold LZRC | 660 → 492 | 0.780 | 0.948 |

Each blocked/native fixture contains an indexed dictionary. The combined block paths read essentially the same payload bytes: the improvement is fewer local ReadAt calls and less temporary heap, not 25% fewer disk bytes or a promised end-to-end wall speedup. MA2229 separates the two allocation levers; MA2230 qualifies header reuse independently without altering the shared block decoder.
