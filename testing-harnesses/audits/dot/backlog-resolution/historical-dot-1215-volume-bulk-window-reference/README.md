# 1215 — actual bounded volume-window bulk prefetch successor reference

Test-only successor to independent native1213 candidate, replay included. On fresh direct remote captured volume export only, use already checked native volume map rows for a logical4MiB window, gather exact referenced distinct data digests and lengths, skip cache hits, batch only when total data<=half existing 4MiB provider cache and at least two chunks. Verify native bulk response and retain immutable chunk bytes in existing bounded cache, actual native read/output still unchanged. Do not prefetch resumed exports, dense over-budget windows, or other members. Actual full/selected/volume scope signed local reference arms compare exact local native output and source body calls with existing lazy provider; no production or wire change. Exact predecessor dependency included. Initial preparation script typo failed before test build; corrected only test source construction.


Exact original historical artifact sha256: 8ef91f4b616228e6c9cb2809d2ddf24f3c81a8b158c22d8807cfcf2dccaf9219. Independent study or checkpoint; not a cumulative patch.
