# MA4686 complete: hold lazy cohort labeling after whole-path test

On the exact DF121/122 baseline, both ordinary and race matched all
12 pack IDs, cohort names, group boundaries, byte offsets, and dry-run
reports. The candidate's applied signed offload verified every byte;
reopened bodies and deep verification matched.

With 1,024 extra hot roots, cohort-enabled ordinary allocation over
three plans was 8.756→8.665 MB (~1%); elapsed medians were 10.29/10.39 ms
for the two stock controls versus 11.12 ms candidate. Race reduced
allocation ~3%; zero-extra-root allocation was effectively unchanged.
No default or production patch based on this. [MA4698](../ma4698/PLAN.md)
instead tests avoiding materialization of hex maps while preserving
the reachability observer and metadata residency proof.
