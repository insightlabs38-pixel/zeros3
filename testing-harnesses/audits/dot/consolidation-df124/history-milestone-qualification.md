# Combined history and sparse-prune qualification

Exact published input: 8ed34fa5c4c0d6b8be500bd4ecf07d57921502b5. Engine cfbfd17c03238ba65ec382bcade38398b7855fa3. Verified content of all 9,125 projected files. All three lanes used the same test binary (97c806aa4295).

| Unchanged gate | Pass | Expected skip | Fail |
|---|---:|---:|---:|
| Standard fast | 2,151 | 292 | 0 |
| Strict retire-all | 2,409 | 282 | 0 |
| Strict native authority | 113 | 11 | 1 |

Strict retire-all ran all 2,691 selected tests fresh after preflight scratch recovery and included the 2 GiB-bound test. The failed scratch preflight ran no retirement tests; no budget, selector or coverage changed. The fast and retire-all lanes had no unexpected skips.

The native failure was TestAuthorityPersistenceLossModel only: this host denies ptrace child tracing (PTRACE_TRACEME: Operation not permitted). This is not a fully passing native authority lane. No assertions were changed or waived.

Evidence SHA-256: fast d1a16db4c06cbbf3d3214ce8cdc0e62803f3539d8851f519ed657fee8111b318; retire-all 691d7cec1c7449b3a86ff4f655ee5dfe4bd2b0b7ab7d2f3a5b6c1dfe96714282; native 5dcd14740d6bc18b6f36a74089fac3535ab29f5370df2a99986a35e772edfc35. The existing 20-part cumulative replay and all native files are unchanged.
