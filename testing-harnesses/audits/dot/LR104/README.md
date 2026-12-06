# LR104: multipart recipe pages after accounting for sealed history

Native content-addressed multipart pages require J2. Native compressed
sealing is v1-only. Do not treat these as independent toggles on a single
format. This audit used three supported native arms, true created/uploaded
recipes (11 or 13 MiB per source), and actual durable part replacements
without charging repeated ingest of the already verified body. Reopen
checked exact current refs, length and part order.

| 72-record incremental phase, J2 | Inline journal allocation | Pages: added journal + added page files |
|---|---:|---:|
| Same recipe | 1,171,456 B | 45,056 B |
| Correlated recipes | 1,183,744 B | 176,128 B |
| 12 unrelated recipes rotated six times | 1,175,552 B | 176,128 B |
| 12 unrelated recipes used once in increment | 196,608 B | 151,552 B |

The first stage seeds all recipes inline, then compares equal replacement
records. In an independent store with pages enabled **from the first
upload**, the measured raw journal + recipe page + sealed segment files
were: repeat 53,248 B J2 pages vs 81,920 B v1 sealed; correlated
188,416 vs 114,688 B; rotated unrelated 188,416 vs 729,088 B. These totals
exclude other namespace artifacts and all body chunks. Correlated inline
recipes compress well across row boundaries, enough to beat paged J2 on
this fixture despite much greater unsealed write size. Don't recommend a
migration from this small evidence.

Offline exact model, not a format change: dense binary refs and a
72-recipe dictionary were round-tripped and deflated over real ref
sequences. Rotated unrelated yielded 96,441 B dictionary vs 433,801 B
dense and 487,269 B JSON after the same model compressor. When the 12
unrelated recipes appeared once, dense 72,306 B beat the 76,311 B
dictionary. A dictionary therefore needs a size gate; smaller groups
missed much of the longer reuse. Native warm opens were measured but are
millisecond-scale and not sufficient to rank formats here.
