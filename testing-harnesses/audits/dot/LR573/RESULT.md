# LR573 | Budget the verified index, including rebuilds

Synthetic reuse traces parameterized by the actual LR569 16 KiB-grid response and call counts and LR572 one-pass build. Charge encoded metadata plus compact per-entry starts. Compare no index, eager rebuild, 12 narrow misses, estimated file-byte payback, and payback with a frequency guard when evicting a resident. The model never carries evidence across identity change. All paths are modeled, not production results; the request profiles are two archive measurements and score state itself is not charged.

| Trace / budget | No index | Eager | Narrow-miss count | Payback | Guarded |
|---|---:|---:|---:|---:|---:|
| Four-request cold objects / 32 KiB | 164 MB | 768 MB | 164 MB | 164 MB | 164 MB |
| Stable hot set / 32 KiB | 208 MB | 1,057 MB | 134 MB | 139 MB | 139 MB |
| Same hot set / 16 KiB | 208 MB | 1,866 MB | 240 MB | 210 MB | 176 MB |
| Rapid identity turnover / 32 KiB | 208 MB | 1,114 MB | 283 MB | 212 MB | 212 MB |

Totals are local file bytes including new proof builds; serving file calls are separate and setup calls/CPU are not priced. The model rules out eager indexing as a general default. Even a simple warm-access count thrashes when the working set exceeds the charged budget, and estimated prior savings do not prove a future payoff after turnover. Prefer co-producing an index during already required verified work, and only consider lazy admission with pressure and churn controls. Run model.js with Node to reproduce raw/golden.json.
