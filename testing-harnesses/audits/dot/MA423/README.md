# MA423: defer slot writes instead of cloning the code region

**Qualified in isolation, outside selected chain.** The scanner reads a fixed left context, so delay overwrites until the maximum look-back has passed. The actual displacement to inspect is ahead of that context and remains unmodified. A small fixed queue holds only disjoint and pending slots; exact write order and restart span recording are unchanged. No wire change.

Dense reference fixtures and a real 17.1 MB executable matched every canonical byte and every serialized restart/exception table. Native normalization allocations 23.32 → 15.44 MB; median 78.98 → 78.34 ms on this run, no speed claim. Native B9 restore-edge and producer checks passed. This arm is not part of the MA419–MA422 composition; isolate the marginal CPU cost with streaming restart tables on several different binaries before selection. Reproduce from MA414 with candidate.patch and the two test sources.
