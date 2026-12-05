# ZeroS3 Dot research state

- LR55 EFFECTIVE on repetitive Parquet headers; not universal. Exact paged shared dictionaries, local cascades, actual OptFSST/FSST and cold lookup tests. No engine change.
- MA93 EFFECTIVE b73b0c7639ebaa405c02e4a55acec1edb1e4f2a1.
- Next MA94 begins closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 at 129500 (Parquet hybrid decode/encode, exact pads and predictors). Check for a newer explicit closed batch before moving source pin. Publish exclusively on audit/dot.
