# MA2216: Verify exact publication through binary offload planning

Four independent clones of one versioned seed store with a live snapshot. Use the MA2215 four plan modes, the same source mtimes preserved by the clone, and a new in-process S3 origin for each. Apply all publications, require full origin object verification, close and reopen each store, and compare SHA-256 of the resulting stub and sidecar files.

Each arm publishes 12 packs in seven identically ordered groups. All 24 paired stub/sidecar file digests match stock in every arm, including object identity/offset/digest metadata. The snapshot survives with the expected entries, and all 72 signed current whole/range responses match. This proof isolates successful publication behavior; it makes no wall-time claim. Existing operation and race tests are part of standalone clean qualification.
