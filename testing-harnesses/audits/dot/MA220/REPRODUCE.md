# MA220 reproduction

Use Go 1.27.0. The base is selected MA219
681c236c08b86ba38937e7ff287a5cbe9f43a83df119622668a62f3e5890fb76 on
closed DF45. Use zero fuzz. Selected patch applies directly to this
base. To reproduce native ablations apply inventory-fold-lab.patch,
copy code/native_inventory_test.go.txt as a root test, and run
TestMA220ReaderInventory. MA220_INPUT unset uses deterministic bytes;
set it to MA216's standalone ELF for the alternate asset. The fixture
logic derives from earlier ZeroS3 MA171 code; no external code imported.
All policy values are serial lab controls.

Use code/card_test.go.txt to reproduce the first cardinality experiment.
Add wide-gate-ablation.patch then optionally tight-gate-ablation.patch,
and use code/card_gate_comparison_test.go.txt instead. Policies 0, 1,
2 mean stock, ungated collector and header-hint collector. The first
helper pilot used non-canonical default descriptor labels past ten
manifest entries and was correctly rejected; preserved raw only.
The final fixture assigns exact lexical keys. Six repeats/case rotate.

The independent exact inventory proof is formed by copying
code/isolated_inventory.go.txt plus code/proof_test.go.txt to a scratch
Go package and running both TestInventory tests under race. Root
focused tests use the exact noninstrumented candidate. The expected
maintained invariant is exact accepted plans, equivalence of the
occurrence bound and deferred failure category, not identical strings
for simultaneous incompatible lengths.
