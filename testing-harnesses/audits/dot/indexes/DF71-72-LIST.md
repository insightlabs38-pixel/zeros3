# DF71/72 LIST audit handoff

Base: `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Publication: `audit/dot`, no mainline changes. A patch below is against the exact base unless marked experimental; all retain record checks, XML semantics, existing manifest bytes and namespace authority.

## Qualified candidates
- [MA1386](../MA1386/RESULT.md): one cumulative compatibility patch; use instead of stacking the three standalone patches. 17 targeted normal and race groups, both Linux builds.
- [MA1375](../MA1375/RESULT.md): scope grouping to predicted descriptor churn, otherwise reuse one bounded raw/decoded scratch on qualifying pages. Supersedes MA1360/1366/1370. [MA1377](../MA1377/RESULT.md) verifies independent DEFLATE on both pack headers. [MA1374](../MA1374/RESULT.md): 29–67% less allocation on three eligible signed read layouts with the same stored packs.
- [MA1381](../MA1381/RESULT.md): response scratch, independent of the pack reader. Two nonblocking idle slots, 512 KiB total cap. [MA1379](../MA1379/RESULT.md) measured 55–64% lower allocation in 1/4/16-client tests with MA1375 already applied. Do not add the separate percentage reductions.
- [MA1383](../MA1383/RESULT.md): optional cursor ownership cleanup; little measurable work saved on authentic release names, clearer gain only on dense long delimiter groups ([MA1378](../MA1378/RESULT.md)).

## Retained experiments, not recommendations
- [MA1372](../MA1372/RESULT.md): leaving tiny manifests raw buys faster LIST at extra pack bytes; narrow effect. Prefer preserving normal compression and optimizing its read path. [MA1371](../MA1371/RESULT.md) found worker count did not explain codec mix in preserved clones.
- [LR469](../LR469/RESULT.md), [LR470](../LR470/RESULT.md), [LR471](../LR471/RESULT.md), [LR472](../LR472/RESULT.md): physical coalescing is useful for clustered lexical pages but not for interleaved tenants by default. Actual warm reads and model results are reported separately.
- [MA1380](../MA1380/RESULT.md), [MA1382](../MA1382/RESULT.md): URL-size estimation volumes look promising in escaped and skewed-long-key fixtures, but unqualified for normal signed traffic.

## Reproduction
The commits add patch and test artifacts, not live engine edits on this branch. To try a selected patch, check out the exact base in a disposable worktree, apply it with zero fuzz, copy its supplied Go tests to the module root, and run the named focused selection and its race variant with Go 1.27.0. Release-path qualification also needs the archives and pinned SHA-256s in its receipt. Producer identity and both Linux build receipts are included with each standalone qualified patch. Do not stack overlapping standalone patches by guessing at producer-stamp conflicts. These warm local runs do not establish network-tail latency or cold physical I/O.

Release holdout pins (use the gzip archives, not a generated source ZIP):
- curl 8.14.1: SHA-256 `6766ada7101d292b42b8b15681120acd68effa4a9660935853cf6d61f0d984d4`.
- nginx 1.28.0: SHA-256 `c6b5c6b086c0df9d3ca3ff5e084c1d0ef909e6038279c71c1c3e985f576ff76a`.
