# MA493: one-slot header memo earns an independent confirmation
**Promising, not yet selected.** Canonical MA479 vs memo-only source (not stacked with MA488/491), ABBA processes using the MA492 frozen inputs and offsets; 15,360 exact measured physical ranges across all five admitted DuckDB fixtures, exact native object/recipe identities. Active GC and no-GC fixed groups are separate.

| Columns / codec | Ordinary CPU, paired process changes | No-GC CPU, paired changes | Ordinary allocated B/op, paired geomean |
|---|---:|---:|---:|
| 16 / plain | −21.1%, +22.4% | +0.4%, +3.0% | −0.2% |
| 16 / Zstd | −25.1%, +3.1% | −12.3%, +97.6% | −0.1% |
| 128 / plain | −22.2%, −17.4% | −34.0%, −39.1% | −4.5% |
| 128 / Zstd | +9.2%, −1.8% | −59.5%, −1.6% | +0.2% |
| 561 / plain | −44.4%, −33.5% | −46.1%, −39.1% | −8.2% |

The large reductions repeat for plain 128/561; the noisy narrow/Zstd cases do not justify a claim either way. At 1,024 synthetic columns under ordinary GC, CPU per 256 exact reads is 263→170.5 ms at one client and 246.5→171 ms at four. In dedicated scope checks, memo stores one parsed object for 128 or 1,024 sequential identical headers, while 16 narrow and 45 heterogeneous stored headers remain distinct. Separate raw framing and exact segment offsets are verified.

Seventeen recipe hashes are identical. Producer identity was regenerated and then passed; focused and targeted race (24.078s), vet and standalone build passed. [MA495](../MA495/PLAN.md) tests an independent Arrow writer, four row groups and DataPageV1/V2. Do not select solely on the DuckDB holdout or synthetic widest case. [Raw witness, summary and proof](raw); compressed benchmark receipts use `base64 -d | gzip -dc`.
