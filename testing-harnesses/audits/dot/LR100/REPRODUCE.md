# Reproduce LR100

Use Go 1.27 on a closed DF44 scratch module with cumulative selected patches
through MA162 (50b33eff9e8f3cd2efc050165d8e3273af909b6ea644c125c4ec125b56aa3b2d).
Generate zeros3.go with `python3 code/gen.py BASE > zeros3.go`. Copy
order.go.fixture as order.go and copy panel_test.go, wrappers_test.go and
error_test.go, then gofmt. Run TestLR100MetadataPanel on pinned P2/P4.
0=baseline, 1=four lexical handles, 2=group, 3=P2 lexical, 4=P4 lexical,
5=adaptive group. The early raw p2/p4 panels predate mode 5 and burst tests.
A pack-open counter in the harness instruments openPackMode; for the timing
confirmation set LR100_OPEN_COUNT=off (counter values are then zero by design).
Each set rotates the algorithms by rep+offset.

Run TestLR100LogicalErrorOrder (and race) locally. Build the standalone
adaptive preview with `python3 code/preview.py BASE code/order.go.fixture`
or apply patches/adaptive-preview.patch to a clean BASE instead; gofmt.
