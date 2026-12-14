# MA2921 · Qualify bounded seal scratch as a DF91 bundle increment

MA2917 confirmed full-store reopen allocation benefit after the
already qualified MA2909 bundle on ordinary and small groups.
Retain scratch only across complete reloads with multiple files,
cap raw input at 1 MiB and typed capacity at 16,384 rows. Do not
change partial or active tail refresh, fault handling, format or
row validation. Temporary typed rows are consumed before the next
file reuses scratch, and normal unsealed calls keep owned storage.

Clean independent normal/race repeated reopen on real, freshly
written 24,000-pin ext4 stores in both ordinary/small geometries.
Require exact group files, older state and signed routes, grouped
lifecycle and frame faults, producer identity and Linux builds.
Full patch against original DF91; incremental patch only onto
the exact MA2909 bundle. No cold timing claim.
