# Reproduce MA171

Go 1.27. Assemble selected MA167 from ../RECENT_DF44.md, then apply
patches/selected.patch. Expected cumulative SHA-256:
0d844c04e43c2636914e085300e951b233a49d41d573d19c198261f1a09522c8.
The independent parse.patch and fold.patch each apply to MA167.
Do not apply both independent diffs in place of the combined receipt.

For matched benchmarks:
  python3 code/gen.py BASE code/inventory.go.fixture experiment | gofmt
Use the output as zeros3.go; copy phase_test.go, proof_test.go and
LR108/code/put_test.go into a minimal test module. Run TestMA171 on
pinned P4. Modes 0/1/2/3 are baseline/parse/fold/both. The earlier P2
receipt used the preserved inventory.first.go.fixture and the phase
test only. It predates the small-lane direct append bypass.
Code/summarize.py computes median wall and allocation statistics.

For regression, put the patched engine as zeros3.go in the full
native test module. Run ^Test(Bundle|DirectPackLife_TierRebalanceBundles),
then the narrower -race pattern in TESTING.md. The benchmark tests
require the experiment's toggles, so omit them from a selected build.
