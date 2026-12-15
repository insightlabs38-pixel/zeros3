# MA3642: all-protected proof helps; rare eligibility costs
Normal/race and temp-store exact plan, scoped apply and
durable archive/current after reopening. If all keys
have at most KeepLast rows, nothing is eligible regardless
of date cutoff; no sorted key list or descriptors needed.
This assumes the usual prior snapshot validation unchanged.

At 16,384 all-protected keys: two stocks 2.93–3.02 ms
and 1.584 MB allocated, count proof 0.17 ms and effectively
zero alloc. Same with added cutoff. Date-only no-match uses
the lazy allocation route and saves .393 MB but still sorts
keys. One eligible key loses all allocation benefit and
costs 4.02 ms vs 3.23–3.81 stock. Dense allocation unchanged
in the lazy/count-proof modes. Hold; MA3654 instead sorts
only keys that actually emit, avoiding two full key passes.
