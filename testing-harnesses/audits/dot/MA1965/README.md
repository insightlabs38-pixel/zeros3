# MA1965: Qualify one full manifest validation per export

Both full and delta planning decode and validate the exact
snapshot manifest once. During record emission, the reread
bytes still must match the verified digest. This removes a
redundant parse without trusting unchecked bytes or changing
wire order, schema rules, checksums or snapshot publication.

[MA1963](../MA1963/) measured 20–30% lower cumulative allocation
on 612 small-manifest full/delta/changes-only exports with exact
archive SHA and stats. Larger payload controls differed little.

Eight focused tests and seven race tests passed, covering
deterministic full and delta export, ordinary import, rep
backfill and changes-only semantics. Both Linux targets built;
arm64 was cross-compiled. Producer sums are unchanged and
the unified patch applies with zero fuzz.
