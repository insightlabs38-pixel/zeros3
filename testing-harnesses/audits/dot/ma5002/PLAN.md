# MA5002: signed unchanged-root coalescing, no early parse changes

MA4994's isolated duplicate collapse is worth an actual signed holdout.
Plan a bounded, no-grow shortcut only for identical immutable run rows at
finish, with baseline fallback for small/wide or mixed geometries. Retain
each resolved root verification (including later root failures), permit
identical ID but differing size to remain distinct until stable union,
and prove first-root ownership/size order. Create genuine zero-change
backup generations on a small pre-packed fixture, exercise the shortcut
when cleanup consults all registered roots, use a changed-root control,
and restore protected content after owner churn and real collect. Avoid
changing backup or collector deletion and authorization. Test early ingestor
and sampled reserve separately, never as stacked producer stamps.
