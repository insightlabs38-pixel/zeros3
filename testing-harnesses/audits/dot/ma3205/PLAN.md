# MA3205 · Validate size on the same authority root the point walk proves

Independently test eliminating the additional size-only root read
in authAvailable. Both test arms use the MA3204 point context so
inventory work cannot explain the result. Keep the initial choice
between authoritative and CDC reads unchanged. Validate size
against the actual freshly loaded root used by the graph walk;
unchanged cycle/depth/base/physical component validation. Compare
root reads, exact signed Copy output and ordinary broken-closure
refusal in grouped and legacy layouts. No cross-operation memo,
no alternate storage format, and no skipped proof checks.
