# Reproduce LR99

Use Go 1.27 and a detached DF44 checkout with selected audit patches through
MA161 (source SHA-256 086c09c5649e16dca380d9fd71ec85b79707d8f4965c589f8efe3aa063f30bea).
Generate ordered.go and carry.go with `python3 code/gen.py base.go ordered`
and with mode carry, then gofmt. These are the two independent patches.

In a temporary module with DF44's go.mod but no other source, generate
zeros3.go using `python3 code/combine.py base.go ordered.go carry.go`.
Copy code/{fixture,panel,equiv,open}_test.go and build with go test -c.
On P2/P4 run TestLR99Panel; 0=MA161, 1=suffix order, 2=order/offset.
Each set of three arms rotates through three positions. Ratios are medians
of within-rep comparisons.
Run TestLR99SuffixComparison (80k deterministic ordered comparisons).
For real-store measurements set MA159_STORE to a new path and
MA159_OPEN_N=4200; use TestMA159PrepareOpen then TestMA159WarmOpen at P2.
For the long-store holdout use open_long_test.go.fixture in place of
open_test.go, a separate empty store, MA159_OPEN_N=12000 and
LR99_KEY_PREFIX equal to 35 repeats of revision/snapshot/table/.
For native qualification use the ordered candidate instead of the combined
Apply the test-only fixture updates from MA149/REPRODUCE.md first; the original DF44 remote-index test reset fields do not compile with the selected MA149 source.
file in the complete checkout, and copy only code/equiv_test.go into it.
