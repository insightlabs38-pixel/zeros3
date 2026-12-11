# MA1429: resume from the first deferred pack to restore reach under prune churn

With the test-only MA1428 watermark, four actual history prunes on unrelated keys invalidated prior estimates for 48 partly live raw fixture packs. Their marks and raw data were unchanged. Fixed enumeration re-sampled the first 34 on every churn call and left the other 14 untouched. Resuming the next call from the first budget-deferred pack reached all 48 by call two, without changing downstream candidate order. Both modes remained bounded at 4 MiB of sample payload per churn call.

Once pruning stopped, both reached all packs and sampled zero payload on the second stationary call. Rotation fixes starvation in this control; it does **not** remove global invalidation's repeated-probe cost. The tested cursor affects sample order only, not verification or publication order. This is a scoped prototype and not a default recommendation for applications with a different prune rate or changing candidate set.
