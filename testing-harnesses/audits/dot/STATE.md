# ZeroS3 Dot research state

- MA92 active: closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, zeros3.go 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187. Remapped 128423–128927: physical Parquet page decoders and replay, widening into adjacent callers as needed.
- LR54 closed EFFECTIVE 30bc9c1ef94bb5a1e7ad6671852a8c03251d462d. No engine edits. Retain exact physical bytes and opaque mode for unsupported encodings.
- Use audit/dot only.
