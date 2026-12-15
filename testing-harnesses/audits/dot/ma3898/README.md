# MA3898: two context slots help two-way alternation, churn at three
Ordinary and race price rows agree exactly, with native authenticated
v1/v2 CAR bases and exact current source results. A byte-cap control
checks exactly 256 KiB, the eviction boundary and refusal to retain
an oversize extent. The combined present slices are <=256 KiB;
their digest/declared-length check is unchanged.

Alternating two disjoint copies: one context slot 2,871,680 B fetched,
two context slots 44,870 B (as per-base), retaining 44,872 B; one
slot retained 14,443 B. Shared two-body trace stayed 30,428 B fetched,
30,429 B retained with either one or two. Three disjoint cyclic bases
still fetch 2,608,424 B with either context size. Small clustered
trace saw no additional fetch benefit and more retained slice capacity
with two slots. This does not select a default or justify arbitrary
larger per-request caches. MA3914 tests an actual proved signed
descendant through the native server, not a direct base-call proxy.
