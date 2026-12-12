# MA1938: Bounded merge after buffer reuse

Merge the two ordered unique ID lists from newest to oldest and stop
after exactly the existing global scan limit. Descending merge bounds
the intermediate result even when most candidates are disqualified
later. Retirement remains after the global cap. An independent
hosted model checked 589,824 bounded combinations exhaustively
against concatenate, sort, deduplicate, and suffix selection.
The native test checks each ordered result in a 40-file query.

| Three 768-query traces | Scratch CPU ms | Scratch + empty skip | Scratch + bounded merge |
|---|---:|---:|---:|
| Mixed hits/misses | 20.87 | 21.79 | 19.10 |
| Deep repeated matches | 8.98 | 8.96 | 8.54 |
| Sparse misses | 9.45 | 8.70 | 9.08 |

Six rotated repeats per mode. Mixed allocation 10.47→9.45 MB
after adding the merge. Sparse timing favors empty skipping;
small differences do not choose a new default. This is additional
to, and smaller than, the recurring buffer savings in MA1937.
