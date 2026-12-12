# MA2305: standalone bounded table for small COVER contexts
Base DF82/83 0796cc9ed88035b0f0ab2eb330faddd6a65dd936, engine 649a7525f33c60466fbab33a24e5dac106814c97. Store the existing 20-bit keys, frequency and previous-record/segment counts in a bounded packed table for sample input <=128 KiB. At most 2 MiB for the table; no retained scratch. Larger or other dictionary paths retain the dense implementation. All scoring, ties, read sampling, pricing and stored format remain unchanged.

MA2294 and MA2300 measure this fixed-capacity table, not MA2299's adaptive grower. The two mixed whole repacks allocated 7–8% less and the JSON-only store about 10% less, at equal packed bytes and exact reopen reads. Mixed CPU was inconclusive. The clean direct tests compare actual dictionary bytes before pricing on release files, JSON and near-unique data, including below/exactly/above the sample cap.

Verified: standalone engine blob ed7800df7b66c99ec84ad8560631426f482db03e, 26 matched non-empty pre-pricing dictionaries plus empty controls, 10 focused tests, six race tests, both Linux builds and exact patch reapplication. Run bash ma2305/run.sh after the MA2300 prerequisite.
