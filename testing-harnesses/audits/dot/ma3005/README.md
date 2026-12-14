# MA3005 · Prefix occupancy avoids stride alias

The 16 KiB bitset inspects digest prefixes and influences only
the performance route. Exact full digest-and-length equality
still decides whether a row can be dropped. The map still stops
when there are 65,536 distinct keys.

On 100k-row controls, the bitmap rejected an aligned periodic
stream where the stride built a map despite producing 93,751
unique rows. It selected a moderate-repeat stream that the old
sampler missed: 100,000 materialized rows fell to 20,705. On
clustered and unique controls both selectors agreed; both
reached the bounded handoff under a late shift. All ten exact
final plans matched. On official archives all 54 plans and
18 export hashes/reports matched; selector timing was near
A/A in the shared lane and allocation did not materially change.
Keep the stronger selector for coverage, not for a speed
claim versus the prior selector on that fixture.
