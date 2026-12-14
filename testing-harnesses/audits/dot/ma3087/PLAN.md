# MA3087 · One-stamp DF94 portfolio with the checked LIST improvements

Compose the existing MA3067 DF94 portfolio, MA3083 first-page capture
and sharing, and MA3070 private iterator scratch. Reconcile the iterator
constructor explicitly: share checked bytes only for the first LIST
seek, not later grouped reseeks; reset the private key scratch only
within the same iterator. Do not stack producer-stamped patch files.

Require the namespace-only delta to reverse byte-for-byte to MA3067
before the final one-stamp regeneration. Test checked fills, pinned
generation, reused scratch, signed namespace and archived reads, and
DF94/producer checks normal and race with both Linux builds and exact
final reapply. Keep MA3081/3084 write changes and cache shard experiments
out of this branch-ready portfolio.
