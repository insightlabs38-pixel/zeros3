# MA1427: uniform full-mark invalidation can exhaust the budget on the same packs

48 actual verified raw packs, all partly live and eligible. Fixed liveness and same physical input in all modes. The production sampler's existing per-pass 4 MiB payload limit is unchanged. Counts are distinct physical packs for which the helper produced a sample.

| Policy tested | Distinct packs reached | Actual sample payload over 4 calls |
|---|---:|---:|
| Retain incumbent samples | 48 by call 2 | 5.95 MB |
| Clear partial samples each call, fixed order | 34, never advanced in 4 calls | 16.78 MB |
| Clear partial samples each call, rotate order | 48 by call 2 | 16.78 MB |

Fixed-order clearing left the same 14 candidates deferred every time. Rotation restored reach but still tripled sample work against the incumbent on unchanged marks. This is a helper stress control, not a server throughput claim. Do not adopt blanket refreshing as a fallback; an occasional committed prune invalidation and repeated-churn fairness are separate questions.
