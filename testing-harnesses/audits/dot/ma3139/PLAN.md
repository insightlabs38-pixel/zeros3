# MA3139 · Retain a cached placement estimate across count-only updates

The joint-placement forecast uses only nonzero component membership
and current metadata bytes. addComps currently invalidates the
estimate even when all modified references stay live. Invalidate
at actual zero crossings only; keep the existing metadata invalidator.
No packing estimates or tie-breaks change. Dry-run opt-in policy only.

Replay an exact mixed-overlap and sparse stock/rollback ladder and
count complete forecast scans, not elapsed-time speedup. Validate
independently through real ZeroS3 optimizer candidate generation,
solve and compare the choices and forecast on fresh stores. Keep
this work independent of the MA3131 tail arithmetic.

Do not conflate reduced forecast calls with a faster default solver.
Any eventual clean patch needs a default-policy A/A CPU control:
extra writes to the validity flag with many zero crossings can cost
more than the original one clear even where placement is disabled.
