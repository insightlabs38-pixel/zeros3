| bg | arm | fsyncs/write | put_small p99 | put_med p99 | ingest p99 | read p99 | fsync s/s | dirSync exec/req | write MiB | CPU-s | drops |
|---|---|---|---|---|---|---|---|---|---|---|---|
| none | INC | 1.538 | 49 | 119 | 332 | 33.9 | 0.22 | 0.997 | 4735 | 51.5 | 0 |
| none | SW1 | 1.511 | 67 | 133 | 340 | 37.6 | 0.28 | 0.992 | 4703 | 54.9 | 0 |
| none | SW16 | 1.532 | 52 | 160 | 423 | 39.7 | 0.23 | 0.993 | 4717 | 53.4 | 0 |
| none | B32 | 1.536 | 54 | 144 | 334 | 36.2 | 0.24 | 0.989 | 4816 | 53.9 | 0 |
| maint | INC | 1.515 | 490 | 504 | 581 | 67.1 | 0.54 | 0.967 | 5625 | 84.8 | 0 |
| maint | SW1 | 1.528 | 578 | 616 | 761 | 75.8 | 0.58 | 0.965 | 5658 | 82.9 | 0 |
| maint | SW16 | 1.510 | 434 | 508 | 560 | 62.4 | 0.53 | 0.975 | 5605 | 83.9 | 0 |
| maint | B32 | 1.527 | 315 | 356 | 366 | 58.0 | 0.50 | 0.969 | 5693 | 82.3 | 0 |

- SW1: no gain; none: grouping False, latency False, fairness False, ratios {'fs_per_write': 0.98, 'put_small_p99': 1.37, 'put_med_p99': 1.11, 'ingest_p99': 1.02, 'read_p99': 1.11}; maint: grouping False, latency False, fairness False, ratios {'fs_per_write': 1.01, 'put_small_p99': 1.18, 'put_med_p99': 1.22, 'ingest_p99': 1.31, 'read_p99': 1.13}
- SW16: no gain; none: grouping False, latency False, fairness False, ratios {'fs_per_write': 1.0, 'put_small_p99': 1.05, 'put_med_p99': 1.34, 'ingest_p99': 1.27, 'read_p99': 1.17}; maint: grouping False, latency True, fairness True, ratios {'fs_per_write': 1.0, 'put_small_p99': 0.89, 'put_med_p99': 1.01, 'ingest_p99': 0.96, 'read_p99': 0.93}
- B32: no gain; none: grouping False, latency False, fairness True, ratios {'fs_per_write': 1.0, 'put_small_p99': 1.1, 'put_med_p99': 1.21, 'ingest_p99': 1.01, 'read_p99': 1.07}; maint: grouping False, latency True, fairness True, ratios {'fs_per_write': 1.01, 'put_small_p99': 0.64, 'put_med_p99': 0.71, 'ingest_p99': 0.63, 'read_p99': 0.86}
