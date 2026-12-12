# MA1832: Dedicated raw staging windows, candidate patch

Standalone against DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`.
Contains MA1826, including MA1815's private descriptor path. It is **not**
an additive diff for MA1831, and it does not include MA1824's preflight
or MA1827's locator optimization.

Exclusive offline hot repack only, with no compression/reconstruction,
selected sources recorded as entirely raw, and at least 1 MiB in a
parallel read window. Workers borrow disjoint capped spans; the pack writer
copies the bytes before reuse. The other window is joined even on error.
Serving, small windows, compressed selection and serial paths keep their
existing ownership. The byte-format, stage caps, exact hash checks and
visibility/retirement order do not change.

Exact standalone apply and unchanged producer sums; five focused tests,
four race tests, Linux amd64/arm64 builds. The tests cover actual exclusive
raw repack with signed reads, exact staged pack digest, pending second
window during a forced staging-budget abort, ordinary cancellation, and
existing pipeline/crash/reopen/production ownership tests. No full suite.

MA1828/LR604 measured the test prototype with uniform 64 KiB records.
This candidate intentionally makes no general speed or RSS claim.
Mixed and wider record controls and reuse across multiple output packs
are separate; prefer MA1831 when only the already integrated set is wanted.
