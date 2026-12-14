# MA3151 — skip the temporary pack copy on closed local repair retries

Exact DF95/96 engine, independent from MA3141. A post-repair retry still
copies the entire target file into a new stage before finding all named
records already healthy, then fully verifies the file. Preserve that
full verification but use direct reads on the same opened local pack
until the first actual remedy. At that point use the same staging,
copy, rewrite, verify, rename and sync path as stock. Remote stubs keep
eager copy unchanged, avoiding extra signed range operations and
retaining their read semantics.

Compare the current owner method with the local-only variant in the same
test binary. Attribute exact staging bytes (not elapsed-time or disk
block counts), compare entire final file, expected reports and same
signed donor requests. Reopen and existing atomic publication-cut cases
remain required. A localized header/payload check cannot hide a failure
elsewhere since no-op repair still calls the whole-file verifier.
