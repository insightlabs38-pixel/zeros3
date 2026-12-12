# Portable preparation receipt

Fetched the exact DF79 source and audit commit
`f5668f99d96847b6837a1698ea716f1013ddba19` into a fresh shallow local bare
checkout without updating any remote ref. The published launcher ran
`verify-all --prepare-only`: both corpus SHA-256 checks passed, the
integrated patch applied at zero fuzz and the prepared engine matched
Git blob `1f9d232f9a59ed9e7fb948b58a13d04fc89456c2` byte for byte.
This smoke did not rerun the separate focused and race qualification.
