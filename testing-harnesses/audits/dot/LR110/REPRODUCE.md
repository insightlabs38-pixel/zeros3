# Reproduce LR110

Go 1.27, selected MA172 cumulative SHA-256
68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb.
Create a scratch corpus and use code/download.sh CORPUS. Verify all
entries in code/corpus-sha256.txt from inside that directory. Source
archives are not published in the audit. Add code/price_test.go and
LR108/code/put_test.go to the minimal engine module; set LR110_CORPUS to
that directory and run TestLR110ReleasePricing on P4. P2 receipt used
price.first.go.fixture (rename to _test.go), with the original three
projects. Race repeated cmark-tree, jq-tar, jq-gzip and litestream-tree.

For each row projected total = total - payload + candidate payload.
The native baseline is changes-only with ordinary compression on; the
experiment checks its actual compressed and logical payload counts.
Traces measure individual trial encode time and in-memory replay,
not overlapped I/O or export/import wall. The exact wire length of
independent UUID fixtures can vary slightly across runs, so compare
each row only against its own native baseline.
