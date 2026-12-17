# MA4962: reuse maintenance tier-directory strings

A standalone candidate from pristine DF123/124 f6020da0439d4ae0cfb017bd66b943afba88cefd. The rewrite selector lazily constructs each valid tier's path at most once. Unsupported tier values use the old path construction. Keep the existing path-specific space checks, inflight arithmetic, per-tier cumulative estimates, deferral accounting and zero-floor/ballast behavior. No allocation opt-in, format or default change.

The independent held-input ext4 probe (MA4958) reduced normal allocations 1.398→0.535 MB and wall 6.009→4.356 ms for 4,096 candidates. This is a planner measurement, not whole-maintenance throughput. The clean test compares output against the pinned original selector in a real store. All 593 original observations and kept orders match across auto, explicitly disabled and fixed floors; respective deferrals 574, 0 and 86 are unchanged. Existing admission, concurrent admission, ballast, recall, stage interruption and online rewrite/dead-source controls passed in the two focused lanes.

Publication gate: seven ordinary, seven race, three focused retire-all, both Linux builds and independently checked forward/reverse artifacts. This does not include any co-mounted-device reservation change; MA4960/LR1218 preserve that question separately. Do not stack producer stamps.
