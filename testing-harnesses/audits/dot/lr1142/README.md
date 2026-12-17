# LR1142: a finite-worker bound that accounts for pacing overlap

[MA4640](../ma4640/README.md) fixed nominal request delay and a common
bandwidth gate in signed loopback. The simple additive baseline charges
one delay per wave plus total transfer. It misses that one worker's
delay can overlap transfer from another. Simulate eight workers, each
request becoming ready after its own delay and joining one serialized
byte gate. Reconstruct every measured request count and span byte count
from the verified original intervals before pricing timing.

For separate scattered reads at the nominal 12 ms/8 MiB/s profile,
the actual median was 202.8 ms, additive estimate 300.1 ms, and
virtual gate 191.9 ms. Across 24 ordinary median observations,
mean absolute discrepancy was 18.12 ms additive versus 8.82 ms
simulated. These are errors against a synthetic *paced* test, not an
estimate of actual RTT, WAN behavior, or serving latency. The model
does not emulate timer quantization, CPU contention, TCP, or provider
rate limits, and remains imperfect even in its originating lab.

Reproduce with `node queue.js ../lr1132/native-spans.json ../ma4640/paired.json`.
Checked 45 closed-form limits: no bandwidth cost, zero delay, and
a single worker. A future selection policy needs held-out links
and a hard extra-byte cap; neither arithmetic policy is deployed.
