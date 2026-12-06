# MA157 follow-ups

- Separate cache/network I/O sharing from immutable decoded-model
  sharing: lack of fewer GETs does not imply no work was eliminated.
- Warm read-lock alternative is a shape tradeoff. Test scan-wide
  mixed dictionaries and an explicit one-entry immutable hot pointer
  before revisiting. Preserve exact eviction and bound residency.
- Explore whether waiting for a delayed verified leader hurts tail
  latency under realistic failures. Benchmark strictly bounded
  hedging and a no-hedge baseline without sharing unverified data
  or retaining errors.
