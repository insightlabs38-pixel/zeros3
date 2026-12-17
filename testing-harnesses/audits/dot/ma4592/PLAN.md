# MA4592: remove the registry validation map using sorted rosters
Managed backup verifies live and released registries, which must
already be separately ID-sorted. Compare stock's full map against
a monotonic intersection and an adaptive small-release search.
Measure genuine engine registry encoding/sealing and independent
sparse/dense release sets up to the existing request limit. Preserve
all malformed-row refusals and sealed bytes; no snapshot format or
retention default change.

Production retains at most 4,096 release tombstones; include that
control. The 32,768-release cell is validator stress under the wire
bound, not a reachable production retention policy or prevalence claim.
