# Combined 25-part ZeroS3 qualification

Frozen input: aa993ae6693386bee35658c6b3d1b53d6cbe525b. Engine 837d4b0d836532d9704e8231114eb2ba054f081f. Verified all 9,130 canonical projected files. All three lanes used the same test binary (37feef98280f) and unchanged gate coverage.

| Gate | Pass | Skip | Fail | Fresh |
| --- | ---: | ---: | ---: | ---: |
| Standard fast | 2,161 | 292 | 0 | 2,453 |
| Strict retire-all | 2,419 | 282 | 0 | 580 |
| Strict native authority | 113 | 11 | 1 | 49 |

The retire-all gate did **not** pass. After a runner disconnect, exact cached results were reused and only unfinished or failed cases ran again. Final individual outcomes had no failures, but the gate retained and rejected the original failures: TestCLI_Fork_ResumeAcrossRealProcessKill, TestCLI_SnapshotRestore_ResumeAcrossRealProcessKill, TestFB08NativeWireSelection. No assertion or coverage was waived.

Strict native authority is **partial**, not passed. Its only failure was TestAuthorityPersistenceLossModel because the Linux runner denies child tracing (PTRACE_TRACEME: Operation not permitted). No assertion or gate was changed or waived.

[Sanitized qualification receipt](combined-25-receipt.json) pins the counts and SHA-256 of each original gate record. The native engine and cumulative 25-part patch are unchanged.

In four isolated, counterbalanced retire-all repetitions on each exact engine, both process-kill resume tests passed all four times on both engines. The wire timing assertion failed twice on the previous engine and once on this engine. These comparisons do not erase the original failures or explain the resume conflict; a deterministic equivalent-destination probe is in progress. No gate was changed.
