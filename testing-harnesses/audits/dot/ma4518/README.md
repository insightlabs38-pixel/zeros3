# MA4518: the recipe tree removes cold and small-cache lookups on the wide holdout
Same real public Vortex append, same authenticated 1 KiB body parts, and either a flat existing concat or a shallow tree of existing concat members. Both whole reconstruction and 16 short native reads per cache pass match ordinary/race. Recipe numbers are direct representation-source demand on the in-memory measuring source, not disk or network.

| Recipe layout | Serialized total | No cache: first-pass recipe bytes | 1 MiB: first / repeated | 16 MiB: first / repeated |
|---|---:|---:|---:|---:|
| Flat | 271,189 | 4,339,024 | 4,339,024 / 4,339,024 | 271,189 / 0 |
| 256-member children | 273,760 | 172,358 | 103,721 / 0 | 103,721 / 0 |
| 1,024-member children | 271,852 | 477,833 | 272,425 / 271,852 | 271,852 / 0 |

Data fetch remains 11,120 bytes in 16 calls for each header batch. At small budget the flat recipe is never admitted; larger children churn at 1 MiB, whereas 256-member children stay warm after the first batch. The proof uses constant exact format/chunks and excludes root-store metadata, physical recipe packing, negative cache pressure and wall time. Next test alternates two real files in a signed, fully reopened native store.
