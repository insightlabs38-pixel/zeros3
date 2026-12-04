# LR10: make eligibility cheap without moving an optimizer deadline

**PROMISING mechanism; no operational promotion.** The exact cached minimum eliminates most queue polling overhead on these fixtures. That is not a general read/write tail improvement. Preserve the reproducible lab, not a default change.

- Five full 2026 papers informed the distinction between cheap admission, authoritative work, false wakes and starvation bounds. [Methods](SOURCES.md).
- Incumbent linear scan, exact cached minimum, typed indexed heap, and conservatively stale future minimum all run on DF32's native queue. Native take/finish, output scope order, retry/backoff, max age and configured work budget are unchanged.
- The eight frozen lanes ran 224 timed replays, including Go, Kubernetes and CPython namespace data, hot reuse, 896-wide bursts, cap overflow and a note-heavy control. Each arm separately matched exact due scope/order/accounting; the first two variants also matched exact peek deadlines. The conservative arm can schedule early future checks but repairs them before any due return. Namespace contents are authentic; arrival times are controlled, not customer traces.

| Held-out lane | Exact cache | Typed heap | Conservative future bound |
| --- | ---: | ---: | ---: |
| Go namespace | −97.71% | −97.23% | −97.27% |
| Kubernetes namespace | −97.04% | −95.88% | −96.62% |
| CPython namespace | −92.91% | −92.61% | −91.67% |
| 512-family note-heavy control | −55.51% | −31.22% | −50.39% |
| Multi-overflow stress | −59.36% | −92.36% | −95.56% |

These are paired replay wall changes for queue work only, not the cost of writing data or running the optimizer. The hard cap overflow stress is an exception where the heap and conservative bound substantially beat the exact single-minimum cache. Across held-out namespace runs the simpler exact cache wins this experiment.
Posthoc timer replay removed the artificial peek cadence and modeled native new-family wake coalescence and timer firings. All arms preserved the entire ordered drain trace. The exact arms produced the same false fires as stock; the conservative arm added 43 in Go, 25 in Kubernetes and 15 in CPython. It produced no delay advantage and is not the preferred path.

**Signed scratch lane:** 15 trials, 11,520 signed PUTs and 11,520 concurrent hot GETs; every newly written object was also reread and SHA-checked, and each eligibility queue drained to zero. Exact-cache peek p95 fell from 37.8 µs to 0.681 µs (all five paired trials faster). Median paired signed PUT p95 was +3.13% and GET p95 −5.40%; total wall −6.28%. Heap showed +5.15% GET p95. Neither meets the frozen operational bar. The benchmark used one explicit peek per acknowledged PUT and no optimizer work during timing; real wake coalescing can make the total savings smaller.

The actual DF27 native scheduler also passed the same four tests for each forced arm, including optimizer churn and shutdown. Eight race-enabled tests covered the exact-cache scheduler and the reduced signed lane. Native optimizer runs qualify behavior; they are not the signed performance trial.

If this is revisited, start with native deadline/wake rate and queue CPU profiling on actual high-cardinality service traffic. Use the exact cache first; do not change maintenance debt or budget on the evidence here.
