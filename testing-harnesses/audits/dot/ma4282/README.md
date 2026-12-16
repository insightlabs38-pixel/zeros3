# MA4282: scoped Parquet parser benefit survives signed-range handling

Replayed the same two hash-pinned 192/768-column native DuckDB files
with a test-only toggle for MA4266, six alternated pairs, per-store
parsed-object cache off and 96 MiB budget, concurrency 1 and 8.
All narrow/partial requests hit the typed engine and returned exact
signed bytes. No new production patch. The ordinary whole GET placebo
used the existing non-typed route and had flat allocations; it is not
a native whole-parser benchmark.

| Signed partial read | CPU change across 8 cells | Allocated bytes | CPU pair wins |
|---|---:|---:|---:|
| metadata | −35% to −62% | −27% to −44% | 48/48 |
| one selected column page | −39% to −51% | −29% to −45% | 48/48 |
| mixed small, footer and up-to-256 KiB typed reads | −9% to −21% | −12% to −15% | 41/48 |

Direct parser controls also cut CPU roughly 45–58% across six
fixture/shape cells. These are process CPU, not end-to-end remote or
device latency estimates. Whole control elapsed varied while doing
the same allocations and no scoped parser work. Cache setting and
request mix remain dimensions, rather than averaging unlike workloads.

Native normal and race outputs are exact, 336/56 signed observations
and 72/12 isolated parser observations. Production patch stays the
single clean MA4266 artifact; no date/identity or format migration.
