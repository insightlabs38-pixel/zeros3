# ZeroS3 Dot research state

- MA96 active: closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, Snappy fragment/predictor family 130236–130559 and adjacent Parquet and SST calls.
- LR56 PROMISING 70b5dacdc51fb5f623437cb3c5fff53a789a71c9. Native content-defined nodes retained; read/reuse tradeoffs documented.
- Next exact experiment: independent no-copy padded input, endian loads/long matches, CRC hashing, and fragment replay/compare-only, with real producer bytes. Publish only on audit/dot.
