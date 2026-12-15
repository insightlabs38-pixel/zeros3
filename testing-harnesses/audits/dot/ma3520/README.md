# MA3520: lazy multipart index cold/warm and actual mutation overhead
Ordinary/race proved matching signed DELETE responses, exact visits,
stable retained members and derived counts after real create/abort.
Eight balanced normal rounds with two stock copies at each shape.

- 16,384 synthetic active uploads: cold build 1.05–1.24 ms vs stock
  medians 0.39–0.49 ms; warm 0.14–0.18 ms.
- 65,536 synthetic uploads: cold 10.80–12.07 ms vs stock 4.29–4.68 ms;
  warm 0.27 ms. Warm won against both stocks 8/8 in all four shapes.
  Fanout was 16 or 1,024 distinct bucket names.
- At 65,536, separately timed 64 real durable upload create/abort
  cycles took 0.43 -> 0.49 ms (16 buckets, 2/8 favorable) and
  0.40 -> 0.48 ms (1,024 buckets, 1/8 favorable). At 16,384 the
  timing was mixed. These are local test-runner times, not a sync
  or throughput guarantee on deployed storage.

Hold an automatic first-delete build: it adds a lock cliff to
one-off cleanup and charges ongoing writes. Retain the exact
prototype for conventional repeated wide cleanup, and keep
MA3518/MA3522's no-index fairness path independent.
