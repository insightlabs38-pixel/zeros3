# ZeroS3 Dot research state

- MA105 CLOSED EFFECTIVE for local decode allocations; not a throughput promotion. Tested exact owned-buffer and compact per-slot patch preserved. Larger one-walk slabs have measured benefit only for Loop in this run.
- DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 remains the latest closed upstream pin. DF42 was active at c484b4acf8e815e9914fd02a21ea9bca4726b48c, not a close.
- Next LR61: current full-text literature on exact immutable prefix lookup and useful locality; evaluate directory and cache controls on real known token streams, including repeated adjacent release.
- Publish only audit/dot.
