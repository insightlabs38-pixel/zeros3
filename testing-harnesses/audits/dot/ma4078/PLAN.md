# MA4078: reduce independently measured CLR layout allocations

Line-attributed MA4028 profiles, two actual Roslyn MGS1 replays minus
setup: 11.2 MB sampled while appending layout slots and 6.64 MB while
appending blob layout; another 30.0–30.1 MB sampled growing the body
geometry array. Factor exact validated-slot layout capacity and bounded
geometry growth based on the accepted count. A count read from layout
codes only sets the upper limit; the initial and subsequent reservations
are bounded by 64 or 2× already accepted geometries and the existing
format limit. Do not change error checks, tags, slot order, RVA parsing,
or cached body identity. Compare separately and combined on identical
Roslyn components, exact output/work, and the owner managed lifecycle;
ordinary and race. Not composed with CLR class-index or token changes.
