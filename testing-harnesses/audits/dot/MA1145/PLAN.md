# MA1145: qualify the sized root-read path without the benchmark toggle

Build one standalone patch from the MA1143 bounded allocation lane on closed DF67/68. Keep root parsing, checksums, limits, trusted filesystem/signature semantics and all object identity checks. Check 72 signed cold-cache packed ranges and three whole reads, direct bounded input behavior, deep Verify, strict producer source identity, race and exact zero-fuzz reapplication. Preserve the prior performance receipts and do not describe a cold-disk speedup.
