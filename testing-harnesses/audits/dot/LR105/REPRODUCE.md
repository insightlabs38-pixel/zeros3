# Reproduce LR105

Use Go 1.27 in a scratch native module with the selected chain through
MA167 (92c9f45b630c678add6e57e3969e13e957c1bd0afa95066a192e8763c8c5deba).
Install code/{wrapper,put,model}_test.go.
TestLR105NativeDurabilityGroups additionally uses groups_test.go at P4.
Timing isn't derived from threading guesses: native authored groups are
validated from the actual scratch journal, then each inline recipe is
parsed. Recorded group widths exclude seed uploads.

For record size/lower-bound decode comparisons use record_test.go and
TestLR105RecordRecipeCodecModel at P2. Replace it with fair_test.go
for TestLR105FairMaterialization (the helpers share names). Both roundtrip
the complete reference sequence. The fair panel additionally materializes
and compares existing chunkRef digest strings and lengths for every decode.
These are independent models, not new disk records or deployed changes.
