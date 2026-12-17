# MA4918: hold history grouping through reachability

The candidate retained existing decoded version lists in namespace order rather than first emitting one temporary tuple per version. One-version rows used the original-size tuple. Both lanes matched full serialized reachability, digest insertion order and lengths, signed snapshot pins, an uploaded part, and the existing ordered-observer stream. The observer, mark, incremental graph and memo paths were not changed.

At 12 retained versions per key (2,688 retained versions), median whole scan allocation fell 5.508→5.179 MB ordinary and 5.843→5.515 MB under race, 5/5 against both controls in each lane. Ordinary paired CPU and wall won only 2/5 despite lower medians. Under race median CPU moved 70.775→90.149 ms and wall 50.588→57.878 ms, with just 1/5 paired wins. The one-version case showed no meaningful allocation savings and had a slower race median too.

Do not qualify the reserved clean patch. The allocation reduction is real in this fixture, but not enough to select it with the current timing evidence. For a later retry measure just the traversal/append phase plus a planted many-history checkpoint under load; do not re-run this same fixture. The reopened-stats parser experiment is a separate opportunity.
