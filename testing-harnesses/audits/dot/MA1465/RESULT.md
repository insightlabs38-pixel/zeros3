# MA1465: tiny contexts in real hot packs with both manifests and object bytes

Ordinary stores ingested 192 real release members from each of libpng and Pingora with a consistent archive metadata schema. Force seal every 24/64/128 objects, classify packed records using exact known manifest digests, and keep checked bodies after reopen. This is a controlled ingestion/sealing pattern, not a deployment frequency claim.

Manifests were 6.3–9.2% of logical bytes while often about half of records. The 24-object packs had only 43–48 records, below the priced-path minimum used in this experiment. At the 64-object seal and the 128-object tail, eight packs met the 64–128 row mixed-pack gate. All eight native literal-context previews saved **4–8 KiB** of allocated blocks and preserved every independently verified record. Two staged inputs overlapped training data; among the other six arms there were four distinct underlying cohort slices, all positive. Stock declined its automatic context in all eight. Single-stage timing is recorded but not a paired performance claim.

These are actual filesystem block savings on mixed packs, not the 22–40% manifest-only headline. Next use disjoint training, changed metadata and an exact byte-payoff guard that never replaces a better existing automatic context.
