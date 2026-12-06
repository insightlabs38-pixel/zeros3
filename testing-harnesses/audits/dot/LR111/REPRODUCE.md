# Reproduce LR111

Go 1.27, selected MA172 source SHA-256
68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb.
Prepare the pinned LR110 corpus and export LR110_CORPUS. Add our
code/*_test.go and LR108's put_test.go to an isolated engine module.
Run TestLR111FastEncodePricing (dense, shallow, hybrid gates) and
TestLR111AnchorBudget on pinned P2 and P4. Use code/summarize.py for
anchor receipts. Modes 0/1 dense fresh/reused, 2/3 reuse with floors
1-in-4/1-in-16, 4/5 reuse with floors 1-in-8/1-in-32.
The P4 receipt used the archived anchor.first.go.fixture with modes
0–3; P2 covers all six. Allocate and time full candidate groups, not
synthetic isolated index rows. Independently check every emitted win.

Targeted race repeated cmark-tree, jq-tar and held-out Litestream-tree.
