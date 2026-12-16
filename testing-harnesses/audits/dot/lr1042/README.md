# LR1042: fixed-cost LIST locality probes miss interior bands

[WaRP, Oct 2026](https://arxiv.org/html/2610.29689v1), separates
which payloads are physically adjacent from how already-selected
intervals are merged. Its object-store planner is too costly to
transpose into a local sub-millisecond saved portion of LIST.
[Delta Arrow's reproducible transport test](https://mag1cfrog.github.io/delta-arrow-reader/benchmarks/range-planning/)
separately shows that bandwidth can reverse the cost of merging.
[CloudTS, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-kai.pdf)
makes co-access placement a write-time design decision instead.
For ZeroS3 these suggest separate experiments, not borrowing a
transport threshold or changing pack layout to make a guard win.

The deterministic harness exhausts 256 and 65,536 binary window
masks, plus contiguous bands, two islands and single-band controls.
A window is a potential merge opportunity, not a measured read.
All three guards probe three windows when none are eligible. With
eight windows, probing two at the front and one at the end covers
58.3% of eligible windows in the uniformly positioned contiguous
band panel. Spread initial probes cover 88.3–90.0%, but do more work
on positive pages; none of the three guards sees more than 3/8 of
single-window placements. At 16 windows, head+tail covers just
33.1% of contiguous-band opportunities. Inspect missed pages and
work together; there is no production distribution in this model.

Run: python3 probe.py. MA4314 measures the front+tail policy on real
signed dense, scattered, late-band and middle-band pages. A middle
band that falls back must remain byte exact. Do not move records or
add namespace-specific state on the strength of this model alone.
