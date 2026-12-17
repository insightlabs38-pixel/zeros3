# LR1188: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---|
| probe | 100 | buffered controls | n/a | 475,833 | 6.088 | 12.648 | 42.699 | controls |
| probe | 100 | raw unknown length | n/a | 475,833 | 6.882 | 12.149 | 42.906 | 0/4 / 2/4 / 1/4 |
| probe | 100 | gzip automatic decode | n/a | 83,930 | 7.662 | 10.162 | 13.116 | 0/4 / 4/4 / 4/4 |
| probe | 1,000 | buffered controls | n/a | 475,833 | 6.457 | 8.557 | 9.362 | controls |
| probe | 1,000 | raw unknown length | n/a | 475,833 | 7.282 | 8.908 | 9.527 | 0/4 / 1/4 / 1/4 |
| probe | 1,000 | gzip automatic decode | n/a | 83,930 | 7.688 | 10.792 | 9.513 | 1/4 / 0/4 / 0/4 |

Condition is the configured **Mbit/s** loopback writer pace. Every arm
pays the real signed DF123/124 v3 description and a common response
capture; all client reply bytes were exact, including automatic gzip.
The requested four-item mix repeats two distinct keys, one backed by a
high-entropy object and one by a repeated block. This tests a defined
shape, not typical network traffic or internet RTT/loss.

The documented [Go response contract](https://pkg.go.dev/net/http#Response)
discarded declared plaintext length on transparent decompression; the
raw-unknown-length arm isolates that cost without gzip. At 100 Mbit/s,
gzip sent 83,930 rather than 475,833 payload bytes and won wall time
4/4 (42.699 to 13.116 ms), but allocated 7.662 rather than 6.088 MB
end-to-end. At 1 Gbit/s it won neither wall nor CPU in any of four
matched rounds against both known-length controls. Keep default
uncompressed. A slow-link option merits an independent, disjoint-key
holdout and transport-limit/retry checks; don't use this repeated case
to set a general throughput cutoff.

Pool-state caveat: the writer can be reset and reused, but
[Go permits sync.Pool to discard entries](https://pkg.go.dev/sync#Pool)
and this harness force-GCs before samples. There is no guarantee each
sample uses a retained writer. Treat the result as an observed
uncontrolled pool state, not a guaranteed-warm codec bound.
