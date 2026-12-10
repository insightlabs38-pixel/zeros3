# LR412: recent repeat takeover improves shifts but not all bursts

Under the 2 MiB typed cap, require two recent observations of the candidate after the prospective victim's last touch before overriding segment-weighted admission. Native physical replay and alias budget checks match on all patterns.

On a hot-root shift, hits improved from 57 to 80 versus segment weighting alone (LRU 78), while only one eviction occurred (LRU 14). CPU ratio versus uncached was 0.51× (weighted alone 0.63×, LRU 0.52×). On short bursts, takeover improved weighted CPU 0.98× → 0.68×, but still trailed LRU at 0.56×. In mixed round robin and scan-return, resident hits/evictions exactly matched the protective weighted baseline. This is a credible adaptive alternative for one-wider-than-budget working sets, not enough to change the shared read cache default. The independent hosted randomized sensitivity script and raw ratios are included.
