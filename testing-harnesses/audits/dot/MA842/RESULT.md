# MA842: the REF allocation improvement holds in real SHA-256 packs
Generated four 1,024-object packs using the same pinned archive content and official Git SHA-256 repositories (SHA1 comparison uses the separate older fixtures). Git 2.56.1 strict index verification passed for all four; hashes and source archive receipts are preserved. The exact clean MA833 and MA838 binaries verified identical Git representation IDs and authoritative object bytes in 88 native builds. Ratios below are patch/base within eleven fresh process pairs per fixture.

| SHA-256 workload | Paired CPU | Wall | Allocated bytes | CPU wins |
|---|---:|---:|---:|---:|
| Git REF | .875 | .959 | .474 | 9/11 |
| Libarchive REF | .852 | .895 | .502 | 9/11 |
| Git OFS | 1.043 | 1.082 | 1.000 | 3/11 |
| Libarchive OFS | .956 | .961 | .999 | 9/11 |

Both REF workloads saved allocated bytes in every pair; construction CPU improved about 12–15%. The new tiny SHA-256 control run (44 fresh process receipts, each with 384 measured resolves) did not reproduce the earlier SHA-256 REF slowdown (CPU .939, near-identical allocations); the tiny OFS CPU was 1.006. Large Git OFS had an observed time regression again, unlike Libarchive OFS. Do not generalize the REF benefits to OFS.
[Fixture checksums](raw/fixtures.log), [summary](raw/summary.txt), [receipts](raw/receipts.txt). No changes beyond the audit branch.
