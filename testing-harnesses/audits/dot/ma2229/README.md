# MA2229: Split read-index builder allocation levers

Repeat the actual raw, DEFLATE+dictionary, and LZRC+dictionary serialized-index comparison with header reuse disabled in every arm. Factor direct writes into the final slice versus validation without materialized decode arrays separately. All 1,176 outputs exact against stock.

| Arm | DEFLATE allocation / wall | LZRC allocation / wall |
|---|---:|---:|
| Direct data fill only | 0.849 / 0.968 | 0.805 / 0.961 |
| Validation-only parser | 0.949 / 0.966 | 0.984 / 0.961 |
| Both | 0.798 / 0.942 | 0.789 / 0.943 |

Paired medians; each allocation improvement above repeated in all 7 pairs. Raw allocation essentially unchanged, timing mixed. Direct fill captures almost all allocation benefit on LZRC and most on DEFLATE, without touching the shared decoder. Prefer to qualify that and header reuse; leave the shared-parser modification out.
