# Primary native acquisition

135 alternating trials; both authentic datasets and all modes retained identical output by corpus. Get tail is over exactly the first 100 ms of scheduled arrivals. Wall ratios below are paired medians for maintenance; p99 ratios are paired medians and therefore need not equal the ratio of the listed marginal medians.

| Corpus / pressure | Existing → fixed16 foreground p99 | Paired p99 ratio | Paired background wall ratio |
|---|---:|---:|---:|
| SQLite steady | 26.83 → 10.56 ms | .400× | .997× |
| SQLite burst | 27.90 → 10.35 ms | .364× | 1.105× |
| Go executable steady | 43.73 → 14.53 ms | .370× | 1.037× |
| Go executable burst | 38.92 → 16.02 ms | .441× | .948× |
| SQLite sparse, max of 25 per trial | 26.58 → 11.71 ms | .469× | 1.224× |

Fixed16 moved 14 preparation windows to 56 for the same 896 records. Existing duty was unchanged and observed adaptive waits were substantially below stage wall. Fixed16 idle background wall ratio was 1.082×. Instantaneous pressure almost always retained fourteen windows and its foreground results did not consistently improve. The foreground-alone baseline is materially faster (about 1–2 ms p99), so the narrower window does not remove all interference.
