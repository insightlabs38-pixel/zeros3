# Reproduce MA173

Go 1.27. Apply patches/residual-wire-preview.patch to selected MA172
(68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb).
Preview SHA-256 a8373c5b58a466026a102e8665dbe6d888741636cfd2d93726fbff116dd2e769.
Or generate with code/gen.py BASE code/residual.go.fixture | gofmt.
Build BASE unchanged as the MA173_OLD comparator binary. Prepare and
hash-check LR110's cmark/LZ4/jq/Litestream corpus; set LR110_CORPUS.
Run TestMA173 using code/{roundtrip,fence}_test.go and the
LR108/code/put_test.go wrapper in a minimal module. Preview export is
a private scratch entry point; no ordinary CLI command opts into it.
First fixed P2 receipt used the preserved roundtrip.initial fixture
with its earlier boundary case. P4 adds baseline verify/import and
logical extra-read tracing. The final receipt adds cross-build legacy
byte equality and remote/budget gate controls. To reproduce the first
rejection, generate with code/residual.first.go.fixture instead.
Native standard regression runs ^Test(BundleDelta|MA173ExactResidualBoundaries).
