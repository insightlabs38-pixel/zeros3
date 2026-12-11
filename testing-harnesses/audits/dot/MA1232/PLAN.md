# MA1232: verify immutable multipart replay against a signed loopback origin

Use MA1228's immutable extent geometry on a controlled ZeroS3 test
origin. Compare current buffered multipart upload with a test-only
fixed-length reader per signed part and the same XML completion.
Retain exact per-part payload proofs, whole object read-back SHA and
descriptor lifetime through request-body close. Serial correctness
screen only; no production request-runner changes, real buckets,
concurrency/throughput/peak RSS claim or weaker signing.
