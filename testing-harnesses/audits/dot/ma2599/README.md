# MA2599: do not replace the directory plan on upload fallback

An upload failure occurs before native object commit. Preserve
the observed local file stat, the signed native discovery, the
exact ordered chunks already scanned, and the original remote
preconditions (including the MA2596 generation when negotiated).
Retry remaining chunks but do not turn a shared upload failure
into an unrelated fresh sync of a newly modified source, or
credit old chunks to a newer source body. Do not recategorize
an earlier acknowledged chunk that the new negotiation also
needed to upload. Ordinary single-file sync still uses its
original discovery, fallback, stat and commit flow.
