# LR-ZIP-BOUNDARY: entry-aware cuts trade a little space for a shorter modeled read

Nine release-derived STORE-only ZIPs, three release histories, three cutting rules. Native ZeroS3 decoded each exact original ZIP. Every candidate kept identical canonical stream SHA; only the chunk roster would change. Storage charges native pack-record price and per-pin digest/length fields; archive metadata is held constant in this comparison. The p95s below sum complete touched record prices for the newest archive. They are not actual local pack or device bytes and do not account for partial block reads.

| Family | Restart at entry size | Newest stored body | Three-version body | Entry start p95 | Interior p95 | Crossing p95 | Uniform p95 |
|---|---:|---:|---:|---:|---:|---:|---:|
| curl | 32 KiB | +2.03% | +2.23% | -23.84% | -23.84% | -23.84% | -31.40% |
| curl | 128 KiB | +0.26% | +0.24% | +0.00% | +0.00% | +0.00% | +0.00% |
| nginx | 32 KiB | +1.43% | -13.13% | -29.12% | -29.12% | -20.24% | -23.07% |
| nginx | 128 KiB | +0.00% | -0.88% | +0.00% | +0.00% | +0.00% | +0.00% |
| jq | 32 KiB | +0.79% | +1.43% | -41.76% | -41.76% | -41.76% | -41.76% |
| jq | 128 KiB | +0.09% | +0.11% | +0.00% | +0.00% | +0.00% | +0.00% |

The 32 KiB rule cut modeled p95 across all three newest releases, but raised retained space for curl and jq. nginx gives a useful follow-up signal: the three-version body costs 13.1% less although newest-only storage rises 1.4%. The 128 KiB rule leaves read p95 unchanged. Neither variant met both preregistered gates, so do not adopt or generalize. A future gated holdout needs independent archive families and native pack counters before this competes with ordinary CDC.
