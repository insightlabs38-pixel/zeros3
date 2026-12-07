# MA237: Verify the snapshot page union without retaining every descriptor

**EFFECTIVE; selected scope is the ordinary snapshot-page sweeper.**
The sweeper only needs the authenticated page closure, but the
old scan accumulated full portable descriptors. Reuse the checked
summary projection and request-owned scratch; observe each exact
page address at the same point as the stock walker. Keep full SHA,
frame identity, bounds, and fail-closed diagnostics. The rest of
store reachability is unchanged.

215 native closures: 175 across seven generated histories and 40
using the actual closed DF44/45/46 Git file paths and blob-change
relationships (sizes are surrogate). Five arms include old A/A,
stock with a no-op descriptor visitor, projected without cross-root
cache, and the selected projected/cache approach. Every page visit,
unique digest, and corruption diagnostic matched.

| History | Stock cumulative heap | Projected heap | Paired wall / stock A/A |
|---|---:|---:|---:|
| Stable | 129.27 MB | 31.00 MB | .500× / .953× |
| Mixed flat/paged holdout | 342.26 MB | 204.41 MB | .848× / 1.000× |
| Actual Git paths | 49.61 MB | 9.90 MB | .427× / .907× |

The no-op visitor keeps most parse/materialization cost. Projection
with no shared cache still uses 17.15 MB on the Git fixture; the
shared verified cache adds an independent reduction. No page reads
or native validation steps were waived. Paired wall is for closure
verification, not whole-store GC or disk-block savings.

Separate stock and exact selected executables reported 264 live
pages, 172 candidates and 172 removals, identical 876,866 logical
candidate bytes and identical surviving tree/portable proof. 17
focused native and 15 race tests passed; optional scale skipped;
single-file build, vet and zero-fuzz reapplication passed.

Selected SHA-256:
`2130a8ab09f4b488e818475c1993d1d8b60d924be7630d78bbe0393c290301c5`.
See [reproduction](REPRODUCE.md).
