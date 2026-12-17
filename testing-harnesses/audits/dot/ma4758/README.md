# MA4758 complete: eliminate rounded reads on a 128 KiB split tail

Exact 96-record DF121/122 source-text fixture from MA4754. The
new tail is eligible only when the strict batch was contiguous,
earlier records already grouped, and the final remaining range is
one record. A standalone singleton still uses the stock page
lane. All 15 cells passed normally/race with exact pack IDs, signed
readback, proof, grace overlap and old-object collection.

| Live | Strict source bytes | With tail | GETs (both) |
|---|---:|---:|---:|
| 1 | 16,384 | 16,384 | 1 |
| 21 | 129,360 | 129,360 | 1 |
| 22 | 162,128 | 135,520 | 2 |
| 43 | 291,488 | 264,880 | 3 |
| 64 | 420,848 | 394,240 | 4 |

At each tested singleton-tail boundary, the rounded fallback
spends 26,608 extra bytes. Removing it doesn't add requests.
The comparison is scoped to this raw cold immutable geometry,
not compressed, scattered, warm-cache or online carry.
[MA4760](../ma4760/PLAN.md) makes a separate stamp-ready candidate.
