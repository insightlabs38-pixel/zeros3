# D44-I5 follow-through: eight-KiB prepared DEFLATE retaining native pack choices
Independent exact owner DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Unit132 found promising standalone prepared DEFLATE at 8KiB on text, with worse wider and numeric results. This experimental source patch changes only the independent prepared-DEFLATE cutoff in matching pack price and actual encoding to 8KiB. Leaves preset dictionary max record 4KiB and current native numeric/static/reference/cold choices and normal bounds alone. No production adoption.

Six genuine cohorts: 160 actual 4–8KiB CLDR files per two pinned releases, plus dispersed 4/4+1/6/8/8+1KiB records from actual historical engine source, scientific value array, actual binary and real compressed wheel. Native standalone encoding + exact SHA decode for all records, actual native hot pack stage including reference/preset competition, verified pack identity, and actual native price. Two ABBA processes each.

| Cohort | Stock standalone bytes | 8KiB cutoff | Stock actual pack | 8KiB actual pack |
|---|---:|---:|---:|---:|
| CLDR 01 | 166,338 | 164,880 | 37,506 | 37,506 |
| CLDR 02 | 173,801 | 172,672 | 38,130 | 38,130 |
| Source | 287,705 | 285,528 | 86,895 | 86,895 |
| Numeric | 408,007 | 408,007 | 148,223 | 148,223 |
| ELF | 391,975 | 391,566 | 125,566 | 125,546 |
| Wheel | 729,122 | 729,122 | 216,030 | 216,030 |

Standalone real text savings 0.65–0.88%, ELF 0.10%, other level. Actual native hot full pack *identical bytes and ID* for five cohorts; ELF saves only 20 bytes, all exact logically verified. This is the crucial additional evidence: DF137 shared reference records dominate these genuine small real object packs. Standalone full encoder CPU mixed across ABBA (CLDR01 855–870 vs 788–913ms; source254–266 vs267–268ms), no consistent meaningful gain from the new cutoff. Price error improved CLDR01 929→109 aggregate absolute bytes but worsened source 7465→7757; no broad improvement.

Resolution: hold exact tested source variant, do not change default on this evidence. A higher prepared cutoff alone does not recover substantial storage or throughput now that native reference/static/numeric compete. If future workload is predominantly independent metadata records without reference packing, revisit separately with real profiling, or investigate cheaper prepared/static pricing. No cumulative work.
