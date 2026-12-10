# MA1107: projected Parquet recipes admit both wide roots at 2 MiB

Existing per-entry and total shared cache limits unchanged. Verify original recipes in full, retain the LR414 narrow projection, and rebuild only the touched typed segments. All 1,152 signed ranges matched normally and under race; independent Verify did not consult the serving cache. No fallback or charge overruns observed.

| Trace | Prior compact hits | Projected hits | Projected typed charge | Allocation vs unchanged |
|---|---:|---:|---:|---:|
| One wide root | 0/32 | 31/32 | 478,784 B | −57–58% |
| Alternating two wide roots | 0/32 | 30/32 | 957,568 B | −52–53% |
| Four roots mixed | 14/32 | 28/32 | 1,012,264 B | −38–40% |

The two wide parsed wrappers are still rejected by their *separate* generic heuristic charge (~649 KB vs a 512 KiB entry limit). This explains why total charged bytes in the two-wide run equal typed charge even though both reconstruction plans survive. LR418/MA1109 isolate that separate cost; the current probe is neither a product default nor a reason to change shared limits. CPU direction favored projected hits but one unchanged arm was noisy; use allocation and useful-hit receipts as robust evidence.
