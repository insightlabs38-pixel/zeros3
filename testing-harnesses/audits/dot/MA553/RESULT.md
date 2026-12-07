# MA553: sparse region coverage and full sketch-sort cost are different opportunities

**Complete on exact selected MA549.** Three authentic input geometries, native rank and full capped-vs-uncapped sketch order, 472,841 correct independent membership checks plus equal coverage and initial shortlist prefixes.

| Geometry | Targets | Retained region candidates median | Postings length ≤4 | Hybrid comparison proxy vs repeated search | Full sketch fanout ≥64 |
|---|---:|---:|---:|---:|---:|
| curl source members | 208 | 17 | 9,245 / 11,971 | 0.507× | 178 |
| Lua source members | 30 | 23 | 6,047 / 6,293 | 0.402× | 0 |
| actual compressed whole releases | 8 | 2 | 45,711 / 45,711 | 0.755× | 0 |

This uses actual native positional features and relevant input archive identities, but only the in-memory rank kernel, unweighted by shared CDC ownership. The comparison proxy excludes costs of control flow or retaining intermediate zero-coverage candidates, and is not a CPU-speed claim. A bounded merged traversal can help both member families; a capped sketch sort only has demonstrated fanout headroom in curl (median 1,048.5 scored candidates vs retained at most eight). Test both separately rather than assuming a data structure with smaller worst-case work is universally faster.

[Native census summary](summary.tsv), [raw exact receipts](census.log.gz.b64) (base64 then gzip), fixture versions and method in the [plan](PLAN.md). Future high-confidence gates: actual CPU/heap, exact bit sets and reachability order, unchanged small/whole and high-fanout/depth controls. No engine patch selected by this study.
