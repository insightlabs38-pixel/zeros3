# LR430: hold out official gzip release artifacts and a no-reuse trace

Pin exact upstream bytes from [curl 8.14.1](https://curl.se/download/curl-8.14.1.tar.gz) and [nginx 1.28.0](https://nginx.org/download/nginx-1.28.0.tar.gz) via archives.sha256. Do not recreate their gzip stream with the synthetic B8 writer. Confirm native canonical GZIP serving via the existing optimizer; fail rather than count fallback. Keep the mixed SST/Parquet/root fixture otherwise fixed.

Compare 0/512/1,024 KiB decoded windows at fixed 4 MiB total, on identical counterbalanced traces: repeated archive windows and distinct windows with no second touch (aligned 4 KiB ranges). Retain exact signed replay and deep Verify, both cache mechanisms, process CPU and transient allocations. A holdout loss on no-reuse is a reason to keep opt-in fixed tuning, even if recurrent holdouts reproduce benefit. No authoritative source change or new format.
