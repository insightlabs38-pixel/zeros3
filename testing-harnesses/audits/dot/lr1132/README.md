# LR1132: parity coalescing depends on request waves, not gap alone

For a sorted disjoint set of verified output spans and a fixed number
of runs, bridging the smallest gaps exactly minimizes bytes. The
model prices each frontier point as simultaneous request waves plus
payload at interest-relative offsets on eight helper sources. It
also includes one full-member range per helper. A single full-width
read is not accepted as a proof unless the same output SHA is checked.

The two default traces are constructed 16 KiB proof spans, tight or
spread. No result is a measured WAN time, independent helper bound,
fair-share guarantee or preservation of request order under faults.
MA4606 records actual signed read bytes, counts and input intervals;
feed that interval JSON to model.js to size a separate native timing
experiment. Compare equal worker counts, proof granularity and
non-overstated gaps before selecting an automatic policy.

With both native receipt logs present, first run
`node native-spans.js ../ma4606/raw/focus.log ../ma4606/raw/race.log > native.json`.
It refuses mismatched shapes or malformed intervals. Then
`node model.js native.json` prints the cost-model frontier selections,
which are still hypotheses until a transport-matched holdout.

## Native input, Dec 17

`native-spans.json` comes from the hash-checked MA4606 logs; ordinary and
race intervals were identical. Replay with
`node model.js native-spans.json`. The signed cohort geometry collapses
to one window for only 256 extra helper bytes. The model's unconstrained
scattered high-RTT choices approach 8.39 MB, versus the 1.31 MB measured
independent baseline. That is a bandwidth tradeoff, not a measured
latency win. Do not select bridge ranges from assumed RTT alone.
