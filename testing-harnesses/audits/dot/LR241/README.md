# LR241: signed curl holdout for frame CPU pricing
**Decision: no default model change.** Frozen Lua/nginx calibration helps on zlib but does not consistently transfer. On 133 coded curl frames, the existing token estimate was within 4.4% for aggregate time and slightly better than the multifeature fit at p95. The largest observed frame still exceeded either model's largest prediction. This is an independent repeated replay of frames, not a service latency or SLA estimate.

| Model | p50 absolute error | p95 absolute error | Total predicted / observed |
|---|---:|---:|---:|
| Stock | 7.88% | 20.65% | 1.044× |
| Frozen token only | 6.43% | 16.94% | 0.964× |
| Frozen tokens + output + program | 4.92% | 21.24% | 0.962× |

Source is the MA451 native replay pin `65be1c2999e2aca494b4ae396ad19ea10fe0f4974e4ec3e404e5b0b166e2f249`. [curl 8.22.0](https://curl.se/download/curl-8.22.0.tar.gz) and [8.23.0](https://curl.se/download/curl-8.23.0.tar.gz) matched the archived SHA-256s and [official detached-signature key](https://curl.se/docs/verify.html). The key fingerprint and signer receipts are in raw/. No refitting on curl. Use the Go test supplied here and the same matrix as LR240; the included analyzer consumes its prefixed log and LR240’s raw calibration.jsonl; copy the LR222 input helper and LR232 compile harness into the same Go package. Discarding samples without a coded frame is part of the chosen endpoint, not a claim about every frame in an archive.
