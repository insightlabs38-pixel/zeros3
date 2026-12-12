# MA2373: are verified native dictionaries reusable across packs?

Census of native dictionaries in multiple real codec-packed nginx and zstd version histories and two packing targets. Retain exact compressed wire bytes and verify each record's full logical digest, then compare the final native model state for any pair with the same effective dictionary bytes in different packs. Include the engine's dictionary-copy encoding separately, since a logical digest alone does not prove equality of both the encoded stream and its resulting model. No sharing policy or validation changes. Pending.

## Result

99 native-dictionary packs across four lanes (nginx 39/15, zstd 31/14); every pack had one primary and one copy. All 198 records decoded and matched their original logical SHA-256. There were no repeated effective logical dictionaries across packs on either packing target in either history. Therefore no natural verified cross-pack pool-reuse opportunity was measured. The experiment does not establish that matching logical bytes alone would imply equal model state; the exact wire-plus-model criterion remains required if a real repeated policy is proposed later.

The first build used the wrong return type of `loadPackFile`; the corrected reader independently opens each verified local pack, and the full corrected four-lane result is attached.
