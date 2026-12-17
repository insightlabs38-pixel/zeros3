# MA4696: balanced signed fresh-fork and rerun holdout

Use a test-only engine twin that switches exactly one fork descriptor
method. The 128 ordered source objects include eight 3 MiB and 120 4 KiB
fixtures. Interleave stock/lazy/stock for five rounds at fresh, disjoint
destinations; each arm also reruns exactly the same prefix IfUnchanged.
Require identical signed branch results and request counts, no per-entry
fallback, and exact signed readbacks from both size classes. Separate
full-phase process CPU, elapsed and allocation. A few direct descriptor
microchecks do not establish a normal fresh-fork gain. No production
code changes or new route; this is an independent signed holdout.
