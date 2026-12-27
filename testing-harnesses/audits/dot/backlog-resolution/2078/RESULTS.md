# Actual native Hudi captured file-tree generations and incremental bundle composability

Exact unchanged owner DF215, stock test-only reference. All four COW and five MOR actual in-time captured snapshots restored into native file-tree generations; every original metadata/data file path, size, bytes and native generation commitment matched exact archived manifest, including hidden .hoodie paths and MOR base/log slices. Native full deep passed. For each earlier base, independently import actual standard native full seed and native incremental target bundle. All seven target root commitments, exact complete physical target files, and deep checks pass; independently re-open exported target files with hudi-rs: all seven produce the exact final 327 rows and logical SHA. Go and external exit0.

| Table / base → final | Actual full native seed B | Actual native delta B | Delta chunks | Delta payload B |
|---|---:|---:|---:|---:|
|COW append1→delete|61,754|116,036|49|840,840|
|COW append2→delete|116,230|63,233|30|456,562|
|COW update→delete|152,933|33,316|16|185,724|
|MOR append1→compact|61,950|102,797|47|716,971|
|MOR append2→compact|116,646|49,742|28|332,692|
|MOR update→compact|135,470|35,457|20|215,099|
|MOR delete→compact|149,258|23,796|9|131,347|

Actual complete native target bundles COW168,057 B / MOR164,374 B, 76 native chunks each. Native delta savings vs full standard target bundle about31–80% COW and37–86% MOR. This uses identical native bundle format and exact target root, so this is a meaningful native exchange-storage result, not a claim about network throughput or Hudi semantic reader support. Existing native file-tree generation and blob/graph mechanisms already preserve complete Hudi physical capture, while minimal metadata closure and direct timeline semantics remain research. Subsequent 2081 investigates actual reusable multi-base producer work while retaining ordinary native bundle wire compatibility.
