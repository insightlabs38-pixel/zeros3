# Primary literature

- [Fast Integrity Checking for Secure Cloud Storage](https://www.quinnburke.net/papers/2026_tocs__dmt.pdf)
  distinguishes reuse of already parsed or verified structure from
  physical reads and applies bounded caching across files. In ZeroS3,
  reuse is scoped to one catalog and never elides fresh checksums.
- [MlsDisk, FAST 2026](https://www.usenix.org/system/files/fast26-xu.pdf),
  §§3–4: separating durable data and validated metadata responsibilities
  makes invariants easier to audit. Structure reuse here does not take
  over the separate portable-identity check.
- [Metadata Write-Once File System, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf)
  motivates looking for immutable structure rather than changing the
  application contract. The reusable unit here is an authenticated leaf
  fragment; archive versions and reachability policy remain unchanged.
