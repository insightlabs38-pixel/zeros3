# MA1809: allocation attribution for the large sparse online repack

Heap allocation samples in separate processes on the same native 32,768-row fixture as MA1807, 5% dead, with stacks filtered to the maintenance pass. These are profiler attribution, not whole-pass peak RSS. The parser's projected index reduced `readPackLayout` callback attribution from about 5.29 to 3.50 MiB in the matching sampled shape, without touching the much larger carry stack. Full native allocation timing in MA1807 corroborated only a small whole-pass effect.

Carry was the largest profile frame. Its direct allocations included ~5 MiB for visited digests, ~7.42 MiB each for required and filtered slice growth, and ~9.34 MiB for a flat verification list. Separately, batch splitting copied another ~7.41 MiB of candidates. These hot paths are a stronger direction than replacing the index loader. The profile also motivated placement-scoped reuse of descriptors for actual raw carry.

Repro with the MA1807 test binary; run matched dead=5, pair=0 stock/projected cases in separate processes with `-test.memprofilerate=1024`; use `go tool pprof -top -alloc_space -focus=maintainPass`.
