# MA2940 · Qualified scoped Copy and Restore availability checks

A single-object closure proof no longer builds the full authority
roster. Point refreshes, original root reads, dependency checks,
component-length checks, ordinary fallback and full reachability
reporting are unchanged.

The standalone exact-DF91 patch passed nine core groups plus a
separate depth-three delta holdout normally and under race. Each
mode verified 44 signed native Copy/Restore reads plus 24 reads
through a real delta while 96 unrelated authority bodies were
published. Producer identity and both Linux architectures passed.
The completed core receipts survived a cloud reconnect and were
reused for the added holdout.

[MA2937](../ma2937/README.md) supplies the paired measurement:
16 copies plus 6 restores on the 8,192-object fixture took a
median 62.9→12.7 ms and allocated 24.47 MB→328 KB. Not a claim
about HTTP throughput or every inventory size. The standalone
source stamp must not be stacked with other release stamps.
Reproduce with `bash ma2940/run.sh`.
