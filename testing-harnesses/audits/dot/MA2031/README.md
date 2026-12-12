# MA2031: passive goodput estimate while requests overlap
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Four actual
concurrent signed loopback readers, exact ordinary pack bytes;
shared software ceiling 40→8→40 MiB/s. Stock kept its one warm
sample 13.36 MiB/s throughout because the group never drained.
Test-only completion-window EWMA did not change scheduling.
At the end of the three 1.5 s segments it estimated 29.86, 12.14
and 31.39 MiB/s while the proxy last sample measured 27.86, 8.07,
36.12 MiB/s. Fast detection is not guaranteed; it still overshoots
immediately after a step down. Single shaped run, no latency win or
default change.

The [November 2026 BBR IETF draft](https://www.ietf.org/archive/id/draft-ietf-ccwg-bbr-07.html)
distinguishes delivered-rate samples from application-limited
periods. This observes combined HTTP goodput, not path capacity
or congestion control. Request sizing needs a separate exact,
bandwidth-limited and mixed-foreground workload comparison.
