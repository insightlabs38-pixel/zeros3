# MA4220: the exact fully-live sampler saves allocation, not universally time

In the 16,384-record fully-live pack, sampled scans allocate
155,848→24,776 B at the bounded budget and 160,656→28,648 B unbounded.
At 65,536 the matching numbers are 550,872→26,584 B and
554,000→28,776 B. They hold in both verified ext4 page states. Smaller
or half-live cases follow the incumbent path and allocation is equal.

For warmed 65,536-record fully-live packs, bounded samples went from
4.50 to 3.85 ms and unbounded from 4.99 to 4.14 ms (candidate wins 5/6
each). Cold limited went 4.72→4.21 ms (5/6), but cold unlimited was
flat and cold limited at 16,384 regressed in median, 0.94→1.15 ms
(3/6 candidate wins). Do not claim broad time wins from this panel.
This measures the sampler, not complete repack or physical media latency.

Ordinary 384 rows and race 128, across 32 cells each: every selected-byte
count, estimate bit pattern and error matched. Each timed call starts
with mincore verifying zero or all fixture pack pages resident; only
the disposable ext4 pack is advised. The initial Go embed refusal is
retained. The resumed fixture used the unchanged verified MA4198 engine.
