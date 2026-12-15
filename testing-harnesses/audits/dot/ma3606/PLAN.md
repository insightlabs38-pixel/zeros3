# Delay wide part snapshot allocation past bounded validation
MA3594's first-32 identity/ETag guard restores early errors
but its stock-equivalent wide slice allocation precedes
that guard. Hold at most 32 validated immutable pointers in
stack scratch first, allocate the final snapshot only after
they pass, then capture the remainder within the same lock.
Keep the exact error order and unchanged fallback. Compare
two stocks, existing 32 preflight, and delayed-allocation
32 guard across valid, early, just-after-guard and late
cases. Distinguish GC allocation from lock timing; only
follow with writer fairness if this cost control works.
