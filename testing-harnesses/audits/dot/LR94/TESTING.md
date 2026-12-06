# LR94 qualification

- Four ordinary native tests passed on the three-record preview:
  DF23 recode/offload, DF33 selection and both small/large lifecycle
  cases. DF23 wrote 1,495,684 bytes for 4,608,000 logical bytes.
- Two race tests passed (60.403 s) for native recode/offload and
  DF33 selection. Vet, standalone Go build, and patch reapply pass.
  Preview source SHA-256:
  19d31199e2f14d20b0138e45b61f604fa3063e74cef44f414be443c528f556c1.
- 60 rotated comparisons for each live one-stage width, including
  the no-probe fixture. Warm local raw/Deflate pack reads verified
  exact input before any scoring. Packs produced per variant were
  fully verified with the existing engine path.
- Code is an audit-only alternative; preferred source remains LR93.
  No full-suite or physical cold-disk performance claim.
