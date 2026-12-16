# MA4286: factor verified NRC window output and predictor copying

Ordinary and race exact differential rebuilds: 480 cases per lane
cover BF16/F16/F32, pinned prior model bytes, bit patterns and truncated
payloads, plus an exact narrowed control. The two independent factors
avoid either the final reconstructed-output temporary or the exact
same-width identity-predictor copy. Original byte contracts remain.

For 32 isolated full-size OLMo F32 rebuilds, 28.38 MB allocated stock,
19.99 MB with either factor alone, 11.60 MB combined. In the actual
frozen serving panel, 22/24 OLMo windows use same-width NRC and
identity prediction; all 23 Pythia NRC windows are narrowed and
ineligible for either factor. This is a real data-dependent limit.

For OLMo signed 512 KiB, the combined setup allocated **22–26% less**
across six cache/concurrency cells. CPU medians ranged −23% to +19%;
13/18 paired CPU wins, and no reliable whole-panel elapsed improvement.
All four OLMo whole-read cells saw lower CPU in this calibration
(−4–19%), while Pythia allocations were essentially flat and timing
mixed. Baseline/candidate signed bytes are exact with all three rotated
rounds: 528 ordinary observations and 44 combined race observations.

No default or cross-build qualification from this instrumented
test. The clean follow-up keeps the old narrowed implementation,
tests explicit affine prediction, and isolates the guarded changes
without a new format or service-latency claim.
