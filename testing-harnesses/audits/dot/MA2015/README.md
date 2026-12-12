# MA2015: narrow hedge cannot serve the whole waiter group
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Actual signed
local backend, ordinary archive fixture; signed body digest served as
oracle. Six alternated pairs each for fast/slow speculative waits and
one/eight foreground readers. Every 4 KiB response was byte-exact.

- Fast 5 ms bulk: both ~5.6 ms, no extra GET.
- Slow 80 ms bulk: one demand reader 81.6→23.6 ms median for one
  additional 4 KiB GET. The original 256 KiB fetch still completed.
- Eight readers sharing this same page: fastest 80.9→23.0 ms, but
  median ~81 ms and slowest ~81 ms unchanged. Only the firing reader
  can use this narrow shadow answer. Extra traffic still 1 GET.

This is a diagnostic showing an ownership bottleneck and not a product
patch or a real-cloud latency claim. The shaped proxy made small reads
fast by construction. Shared one-page shadow results may help all
waiters at the price of 16 KiB; verify under same-link congestion too.
[When to Hedge in Interactive Services](https://www.usenix.org/conference/nsdi21/presentation/primorac)
motivates measuring congestion caused by redundant work, not only wins.

Apply the generator to temporary pinned source, copy the test, then run
`go test -short -v -run '^TestMA2015HedgeSharedSpeculativePageWait$' -count=1`.
