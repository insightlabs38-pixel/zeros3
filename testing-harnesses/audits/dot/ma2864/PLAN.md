# MA2864 — Qualify a clean conservative fenced locator binder

Independent patch for the exact pinned engine; reuse the existing
opened-run list and guard on at least 4,096 inventory files and enough
run descriptors to cover the file count. This descriptor sum only
screens profitability; it never asserts physical coverage. Require
sorted legal tier/prefix input before selecting the new path. Preserve
the stock fallback and native full-key, path, count, body identity,
checksum and original per-run precedence checks.

Validate packed fixtures and exact signed reads across dense, sparse,
and absent runs, native split-run/mixed-tier cases, affected existing
locator suites, source stamp, patch reapply, race, and Linux amd64/arm64.
Do not include the unqualified uncovered sweep, directory scan changes,
or identity scratch variant in the initial reusable patch.
