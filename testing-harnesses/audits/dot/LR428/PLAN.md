# LR428: no eligible windows control

Repeat the same fixed 4/8 MiB and 0/1/2 MiB split as LR426 on a signed trace containing only its six Parquet/SST representations and 12 persisted Concat roots. They cannot use the window cache. Exact native reads and deep Verify required; assert zero decoded-window hits/misses/bytes. Quantify the downside of an idle window reservation and identify when fixed budgeting is unnecessary. No engine change.
