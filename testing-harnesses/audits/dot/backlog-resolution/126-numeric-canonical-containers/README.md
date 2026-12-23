# DF139-I3: numeric codec on exact canonical compressed members
Independent unmodified owner DF139 8c8941471b643db3f833a6246fb3f0795041c396, engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Real scientific value sequences from unit108, both development and holdout. NumPy 2.3.5 writes genuine .npz with three typed value arrays and .npy; CPython gzip compresses the latter with mtime=0. These are reproducibly generated containers of actual scientific values, not the original NetCDF/HDF5 container files. NumPy itself and gzip verify exact original decoded values.

Use actual existing native B8 repConstructCanon to form exact canonical body/recipe and prove original compressed bytes. Pack the actual representation components plus native CDC canonical body records in physical verified native packs, comparing codec11 enabled/disabled; raw original compressed archive baseline likewise uses actual native CDC and pack construction. Charge serialized native representation root plus body chunk directory; exact packed record verification, body and original whole hash, 8 native compressed-archive range queries per arm. The canonical body is materialized from verified pack records for this experiment, so range timings are not a native cold served read benchmark.

| Container | Packed raw original+index | Canonical static+recipe | Canonical numeric+recipe |
|---|---:|---:|---:|
| NPZ dev | 6,509,604 | 6,356,939 | 5,454,004 |
| NPZ hold | 6,652,530 | 6,520,460 | 5,563,234 |
| ERSST gzip dev | 2,172,019 | 2,162,661 | 1,800,802 |
| ERSST gzip hold | 2,243,962 | 2,236,494 | 1,857,470 |
| RASM gzip dev | 1,873,039 | 1,825,192 | 1,700,760 |
| RASM gzip hold | 1,914,839 | 1,865,751 | 1,744,416 |

Every original container is byte-exact on both pack arms, not merely decoded equivalence. Existing numeric native canonical route saves 16.4/17.2/8.9% heldout vs packing original compressed archives, whereas static canonical saves only 2.0/0.3/2.6%. Native original compressed archives use no numeric records, decoded canonical body uses 148/54/38 numeric records in heldout. Analysis CPU ~0.62–2.61s in heldout; whole exact replay ~0.31–1.09s and necessarily costs much more than raw pack decode. Native cold selected-read and planner/lifecycle economic comparison remain separate.

Resolution: existing native codec11 and B8 already provide this capability with no new canonical numeric format. Material evidence for using native numeric prices in canonical selection subject to existing policy and measured workload heat. Do not force representation on latency-sensitive archives. Record both producer data hashes and reproducible construction, keep source container identity claims exact. No new production patch and no cumulative work.
