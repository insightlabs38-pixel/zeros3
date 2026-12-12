# MA2435: qualify the exact direct multipart XML patch

Apply only MA2430's direct XML writer to the frozen DF84/85 baseline, with no experimental switch or dependence on resident roster/pagination/ETag/stats variants. Existing response structs remain the oracle and schema; document field order, escaping, timestamps and marker presence are unchanged. Compare the real signed route to stock byte construction for many grouped, flat and part pages, and run original XML/major listing tests, producer identity, targeted races, and both Linux builds. Scope measured request gains to MA2430's same-host baseline.

## Verified qualification
Clean blob `33f7419fbad44293098de88a035d584e8b9054f1`, SHA-256 `f6d465ab613487b3c83a4320e29e2e4a190c41442627a6003f9262239beca174`. Exact zero-fuzz reapplication, seven focused checks, four targeted race checks, producer identity, and both Linux architectures passed. The signed raw oracle checks 16 pages spanning part cursors, escaped keys, empty prefixes, and grouped/flat result counts with both small and 1,000-unit limits. No flag, format change or timing claim beyond the separate MA2430 replay.
