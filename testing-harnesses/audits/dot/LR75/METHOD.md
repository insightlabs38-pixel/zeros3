# LR75 active: calibrate pack window geometry on real demand traces

Preferred MA123 bb2bc5d934def947ff4aae38f04edbb2190e1138ea15134611439b4a2190c346 on closed read-only DF43 1d9128d56b31f1c3a7feb1a2d0c6530579cbaf34. DF44 heartbeat still active and excluded. Only audit/dot publication. Lab policy, existing sparse option and wire format unchanged.

Capture actual per-request pack offsets with existing request authentication unaffected and range bytes checked, from physically packed signed reads and independent native block spans. Preserve per-request order; label shared/concurrent traces and train without accessing future demands. Replay stock extent and residency against real baseline work before assessing alternate geometry. Independently cap retained backing capacity at 1 MiB in every lane.

Compare fixed 16/32/64/128/256 KiB aligned windows, forward-biased reads, and a bounded causal rule that expands only when prior nearby reads support it. Evaluate exact-size and future-aware work only as controls, not deployable optima. Report p50/p95 charged bytes and operation count, exact held-out bytes, early cutoff interactions and adversarial scattered or alternating patterns. Where candidates change actual physical fetch work, rerun the strongest on byte-exact native/signed workflows. Keep policies and negative results even without a robust tradeoff.
