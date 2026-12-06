# DF46 open opportunities

- **I-DF46-001, LR148:** Epoch-based retirement avoids pinned replacement
  on monotonically moving histories (32.7% fewer decoded rows in the
  rolling trace), but missed the held-out 10% gate. Revisit only with an
  authentic long retention catalog that demonstrably ages out prefixes.
  Use existing per-request epochs and bounded arrays; never skip verified
  rereads. Independent from changing the persistent page layout.
- **I-DF46-002, LR147/MA227:** The exact SHA length field is before the
  JSON payload. Simple concatenation of existing page hashes is not an
  equivalent proof. A future size-indexed leaf streaming plan could
  write exact row-byte counts at page generation and prove both the
  claimed lengths and frame identity during each scan. Requires
  format/compatibility analysis and separate CPU accounting; first compare
  retained spans to a two-pass bounded prototype with identical output.
- **I-DF46-003, MA226:** Shape-specific stat hints helped only large
  flat catalog frames. Generalizing to all bounded-file readers would
  charge an extra syscall at highly prevalent small-page calls. Do not
  generalize without independently measuring that caller's row and
  size mix. Candidate MA226 does not change such callers.

- **I-DF46-004, LR149:** Block-aware metadata-page cuts lower fresh
  retained data blocks, but old root reuse pins a conflicting partition.
  Instead of always repaging, estimate break-even from observed unique
  page-byte churn under a frozen retention horizon. Actual old/new
  closure unions and physical peaks must be measured; don't assume
  read-compatible means free to migrate.
