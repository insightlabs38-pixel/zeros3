# MA1211: write verified read-index payloads directly into their output

Four arms, six alternating repeats on native raw, blocked DEFLATE and
LZRC packs at two remote offsets. Identical emitted index bytes, counts
and SHA across all arms. The blocked cohorts covered 160 table outputs
plus cited dictionaries each. All 48 signed short ranges after real
loopback offload were exact.

| Change | DEFLATE allocated bytes ratio | LZRC ratio | Raw |
|---|---:|---:|---:|
| Table/dictionary directly in output | 0.826× | 0.804× | ≈1× |
| Shared validator without unused arrays | 0.951× | 0.981× | ≈1× |
| Both | 0.777× | 0.785× | ≈1× |

**Advance direct output only.** The validator-only incremental
allocation gain is <5%; CPU was mixed and the combined raw control
had a worse paired median. Do not infer throughput from this trial.
A clean independent patch can leave the existing decoder and all
validation unchanged. The block-array elimination remains a more
promising separate experiment on the serving-side byte-range planner
than on this offload construction path.
