# MA1193: bound the reusable verifier workspace on stable files

648 full checks and 162 callback early stops stayed exact on warm
native raw/DEFLATE files and a mixed size-oscillation sequence. Six
counterbalanced pairs per scope. The combination never retained more
than 1.5 MiB within this scoped operation; payload-only holds at most
512 KiB. These are buffer capacities, not process RSS.

| Verifier scope | Payload-only allocation ratio | Payload + reader ratio | Reader median CPU ratio |
|---|---:|---:|---:|
| Small raw | 0.863× | 0.315× | 0.706× |
| Wide raw | 0.850× | 0.258× | 0.947× |
| Small DEFLATE | 0.537× | 0.369× | 0.958× |
| Wide DEFLATE | 0.734× | 0.262× | 0.913× |
| Alternating wide and small | 0.739× | 0.123× | 0.876× |

Reader reuse improved all six wide-raw CPU pairs, but every other CPU
range crosses parity. Together with [MA1190](../MA1190/RESULT.md) it
justifies a narrowly qualified allocation patch, not a general speed
claim. Keep it exclusive to the serial CLI staging verifier; the
global verifier and all integrity/callback semantics remain stock.
