# MA1870: Qualified ordinary Verify and sealed scrub portfolio

Standalone patch against pinned DF79. It combines [MA1869](../MA1869/)
(private local raw and DEFLATE reads, validated header order, modest
local header windows) with [MA1852](../MA1852/) (exact buffer sizing in
the physical sealed scrub verifier). The commands retain their separate
checks. No change to pack layout, serving, remote streaming, validation
depth, or source retirement. Supersedes these overlapping verification
patches; the carry and dictionary portfolios remain separate.

Exact zero-fuzz application, unchanged producer output sums and one
source stamp. Six focused and five race tests, Linux amd64 and arm64
builds. Coverage includes legacy v1 and ordinary packs, actual native
sealed scrub, signed verification reads, exact verifier equivalence,
serial/parallel equality, and remote request-count controls. No full suite.

Reproduce against pinned DF79 with the tests from MA1869 and MA1852.
Allocation results from individual patches are not additive; the
independent combined A/B is separate.
