# Cache-retirement batching: no default change

Stock and batches of 32 or 128 preserved ordered retirement and byte-identical durable journal and reopened views. Nine rotated pairs used real ext4 stores, a 5,632-version dense prune and a 256-version sparse prune, with separate two-reader runs. Readers always returned the same current object.

Dense durable median time was 15.03 ms stock, 15.71 ms in batches of 32, and 17.05 ms in batches of 128. Sparse medians were 36.23, 41.61 and 47.18 ms, with several large outliers. Under concurrent dense reads, reader p95 medians were about 2.2 µs in all three arms; dense writer medians were 25.12, 27.87 and 27.26 ms. Sample counts differed and capped at 4,096 per reader, so these are not throughput estimates. The 32 arm's allocation differences did not settle latency or justify a default change.

The experiment held its mutex for a bounded number of notes and left each publication and counter transition intact. No engine code, purge behavior, or cumulative patch changed. Investigate the cost of repeatedly constructing exact purge snapshots before considering bigger lock batches.
