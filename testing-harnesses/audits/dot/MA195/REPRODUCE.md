# Reproduce MA195
Use the exact MA194 engine, SHA-256
`cef074bd5793b1fa217806b9106cfe3532fe10c318b5f237e66446a150438cbd`.
The standalone test and size-gated preview are in this directory's
active checkpoint. Apply each preview independently to a scratch copy.
Use the LR125 minimal module, LR127 test helper and ma195_test.go.txt.
Build each binary separately with Go 1.27.

Run TestMA195NativeProbes with MA195_N 16384, 131072, 196608,
262144, or 1048576 (three levels: MA195_LEVELS=3) and each
MA195_VARIANT label on the same two-core CPU mask. The 1M paired
recheck order is d1/b1/u1/c1/c0/u0/b0/d0: dispatch, baseline,
ungated and size-gated. No synthetic rows are production data.

Use MA195BloomPredicate and the named FB03/DF21 locator/direct pack
native tests under race. Rehydrate the two scratch-only DF23 reset
helpers as in MA192 before compiling the frozen native tests.
