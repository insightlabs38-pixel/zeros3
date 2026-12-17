# MA4858: qualify the bounded root-hinted row reservation
One pristine DF123/124 source and one producer stamp. Reserve once after
1,024 actually verified rows only if the already hashed root count
matches 4,096–32,768 declared rows. Nothing in that hint decides validity.
Keep original page/portable-SHA checks, errors, and response construction.
Cover exact guard boundaries, signed bytes, portable bytes, an early count
mismatch, a matched root with a missing later leaf, existing restore
differential and witness tests, focused retire-all, Linux amd64/arm64, and
exact forward/inverse. Elapsed evidence remains inconclusive at 24k
despite lower allocation. Do not combine separate producer stamps or
copy either cold-decoder or bounded-hash experiments into the patch.
