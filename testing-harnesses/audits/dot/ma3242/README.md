# MA3242: Standalone exact Stats bucket-union patch

Use the [forward patch](sealed-df9596-stats-no-duplicate-namespace.patch)
on DF95/96 close `e2a62797`, owner blob
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7`. Result
`6a845dd1f9177b94a0a3737969e562cd47fc413e`; [exact inverse](reverse-df9596-stats-no-duplicate-namespace.patch).
This is a separate stamp from the server and maintenance portfolios.

CLI Stats no longer materializes the entire current namespace just
to count buckets. It takes names from the registry and unions the
buckets seen by the already required current-root callback. An
empty registered bucket and a visible object without a registry
entry both remain counted. All manifest, reachability, history,
multipart and filesystem proofs still run.

Real stock/candidate CLI binary stdout and stderr matched byte for
byte on one persisted 271-current-object fixture: seven JSON scopes and
one text scope. Four focused groups passed normally and under
race, including late namespace corruption with no partial report,
both directions of the bucket union, namespace generation damage
and producer identity. Both Linux builds and exact inverse passed.
The separate MA3236 prototype allocated 4.68→4.04 MB at 2,048
objects; the direct CLI qualification here makes no new timing or
allocation claim. No persisted counter or metadata format added.
