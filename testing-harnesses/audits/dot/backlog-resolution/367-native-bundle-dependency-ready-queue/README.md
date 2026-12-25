# 367: Native stable dependency-ready bundle open
Independent accepted implementation based on owner DF151 3286e72a1c89402384bf8287989873c138621f45, exact source blob 41fabe8c60e7769a411d3dde0321347790e42840. Candidate 410f7938ebf49444b9446a244117d8e593f74f27. No format change. Native add returns a structured missing dependency with exact root-kind, id, generation and commitment rather than rescanning every deferred bundle every pass. Ready entries retain original per-pass ordinal order and original requested root precedence. Other error classes and complete native input checks remain intact.

| Actual native volume files/order | Stock median checked open | Candidate |
|---|---:|---:|
|129 forward|21.1ms|16.9ms|
|129 reverse|931.2ms|39.5ms|
|129 shuffled|1617.2ms|51.3ms|
|65 reverse|273.7ms|24.4ms|

Paired rotation uses actual native full/delta exports, real ELF source bytes and actual checked in-place opens and native reads. Mixed snapshot/volume/tree delta permutations, duplicate base files and original last requested root, exact native whole bytes and deep source verification pass. All unchanged owner DF151 tests passed normally (CLI required explicitly built native candidate executable instead of host go stub), then all DF151 tests including CLI and mixed stress under race passed. Compiled producer identity passed. Exact patch replay and candidate byte comparison passed. Initial helper and environment tool failures retained separately. This is an independent patch, not cumulative qualification.

Reproduce on exact source with native.patch; copy the two backlog tests and owner DF151 test into the source checkout, set ZEROS3_BACKLOG_251_ROOT to the authentic corpus root (ELF path in mixed and timing tests), build with real Go 1.27 and run TestBacklogBundleOpen367 and TestDF151, including race. The narrow helper extracts are verbatim owner declarations for isolated local compilation; do not duplicate those when using the complete owner tests. For CLI provide ZEROS3_TEST_BIN pointing to the candidate executable or use a real Go compiler on PATH.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 a16b77b47c1230228a139f67fe83a99846a889b8f4f389a16eeccfc64aff9d3a, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
