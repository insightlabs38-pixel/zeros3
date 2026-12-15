# MA3878: shared-request versus per-base verified extent retention
MA3858's experimental single extent per base could retain N buffers
when one authority read opens N bodies. Compare a single protected
slot at request scope, with the original per-base candidate and no
cross-call slot. The slot carries only verified immutable bytes by
digest, never a locator, file descriptor or admission policy. Return
one identical declared-length check for every use. Test actual CAR
bodies with shared payload blocks plus a disjoint holdout, clustered
and interleaved reads, exact bytes, and total retained capacity after
source close. Do not select a production mode before MA3858 results.
