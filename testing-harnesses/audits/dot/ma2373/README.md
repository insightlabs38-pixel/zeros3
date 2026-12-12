# MA2373: are verified native dictionaries reusable across packs?

Census of native dictionaries in multiple real codec-packed nginx and zstd version histories and two packing targets. Retain exact compressed wire bytes and verify each record's full logical digest, then compare the final native model state for any pair with the same effective dictionary bytes in different packs. Include the engine's dictionary-copy encoding separately, since a logical digest alone does not prove equality of both the encoded stream and its resulting model. No sharing policy or validation changes. Pending.
