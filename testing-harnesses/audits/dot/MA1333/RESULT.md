# MA1333: distinguish the per-pack sampling stop from the pass cap

DF71/72 pack selector, ordinary verified local raw packs. The
128 KiB constant stops starting new samples; it does not truncate
an indivisible verified record. With 256 KiB records and adequate
pass budget, the observed sample is 256 KiB in each raw pack.
The 4 MiB pass ceiling remains enforced in these cases.

| Record size | Logical probe bytes per pack | Compressible selected | Random selected |
|---|---:|:---:|:---:|
| 4 KiB | 49,152 | yes | no |
| 32 KiB | 131,072 | yes | no |
| 128 KiB | 131,072 | yes | no |
| 256 KiB | 262,144 | yes | no |

If only 128 KiB is available in the *pass* budget, the 256 KiB
cases defer with zero payload bytes read. The default with
enough budget distinguishes the source-like 256 KiB case
(67.7% estimated saving) from incompressible data (0%).
A hard 128 KiB record rule would lose that decision. Correct
the interpretation of the budget before considering a write-path
change. These are measured logical probe payload reads, not block
device traffic. No runtime policy change selected.
