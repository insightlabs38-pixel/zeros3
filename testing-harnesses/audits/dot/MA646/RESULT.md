# MA646: fewer root-label allocations, no good timing signal

Built one shared native exact release-history tree, per family: curl 4,406→4,515 members, nginx 496→497, jq 359→393. Hot controls had zero cold packs; the mixed fixture moved old packs cold and added an independent hot payload. Two opposing CPU arm orders A/A and candidate, thirty timed dry runs per shape/arm. The candidate constructed the same owner labels only on first eligible cold reference. 1,080 timed reports were exact; sorted pack-ID/cohort and full JSON report digests matched across all three arms for each seed, not just pack counts.

- Allocation counts fell **8.5–11.4%** and bytes roughly **1.7–2.4%** across curl, nginx, jq and both shapes.
- Hot curl helped on CPU0 but hardly moved in the other direction on CPU8. Hot jq on CPU8 was **+28–33%** against the two raw controls. Mixed cells also had dispersed timing.
- No policy or engine default selected. [MA649](../MA649/PLAN.md) separates exact Stringer formatting from introducing the lazy test inside of the cold-owner loop, which can behave differently under dense candidate sets.
