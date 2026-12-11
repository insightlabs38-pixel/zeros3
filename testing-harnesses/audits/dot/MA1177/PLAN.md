# MA1177: bookkeeping in tier status, independent of tier move planning

Tier status currently builds a hex-keyed live map and recreates its native
digest tables, although the reachability scan directly has them. It also
classifies loose reachable bytes even though the report only uses totals.
Separate these two choices first; preserve every numeric report field,
copies, missing-marker behavior, errors and exact signed reads. Verify an
inline-manifest-heavy fixture, a hand-built legacy receipt, loose files
and real sealed mixed tiers. Measure native report allocation/CPU, not
generic rebalancing speed; do not change apply or pack contents.
