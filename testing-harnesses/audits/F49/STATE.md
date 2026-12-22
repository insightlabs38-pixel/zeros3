# F49 state

Status: active
Owner token: 5ce299fb95f725d924e93b472f3b5380
Lease: held until 2026-12-22T17:09:28Z (renewed 2026-12-22T15:54:28Z by owner token); renewed every 45-60 min while active.
Branch: audit/f49-ordered-stream-storage, directory testing-harnesses/audits/F49 only. Branch base 71678f1da (audit base used by F31-F48).
Engine pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 COMPLETE and integrated; latest closed
published research/next at claim). Partially qualified as recorded by F48 (fast passed on a4ea67b8 same engine blob; authority
exited 1 on two test-only failures, gate not rerun). DF132-DF135 branches are active (not closed), not used.
Predecessor: F48_COMPLETE 2626992be on audit/f48-fenced-publication-recovery, lease released 2026-12-22T14:42:07Z,
author/committer insightlabs38-pixel; verified 2026-12-22T14:44:24Z.

## Checkpoint (dev, 2026-12-22 ~16:00Z)
- Data (scratch /home/user/f49data, not in repo): NAB numenta/NAB@ea702d75 data/, loghub logpai/loghub@dd61d095 *_2k.log (+
  structured CSV for declared time/series), elastic/examples@6d86454e Common Data Formats/{apache_logs,nginx_logs}. Split
  frozen before any measurement: dev = loghub Apache HDFS Hadoop Linux OpenSSH Spark Zookeeper BGL + elastic apache_logs; NAB
  realAWSCloudwatch, realKnownCause (merged by time into one stream each, code/lab/records.py). holdout = loghub Android HPC
  HealthApp Mac OpenStack Proxifier Thunderbird Windows + elastic nginx_logs; NAB realTraffic, realTweets, realAdExchange.
- Candidate: patches/0001-0003 = git am on 7d140c33 (local branch f49-cand 78bd3e56, engine blob b04adc63). Append via
  x-amz-write-offset-bytes, unarchived extend commit (errRootExtends), canonical CDC up to bounded provisional pieces,
  digest-state cache. Tests: raw/tests (focused neighbours 209 pass on cand vs 202 on pin, race on TestF49 clean).
- Dev results: raw/dev/costmap-*.jsonl (code/drv/summ.py). Settled: append/obj 0.28 (logs, 1 line), 0.21 (telemetry, 1 row),
  0.60 / 0.42 at 16; restore GETs = segments; journal frames permanent (~74 B per commit) dominate append's residue.
  Transient write per tiny append ~2.1-2.7 KB (raw/dev/append-amplification.txt): canonical remainder rewrite + manifest;
  K=32 near optimum for flat manifests; no-last-chunk variant 30-40% less but loses all canonical boundaries (rejected).
- Layout lab dev: raw/lab (ordered/series/hybrid frames vs zstd and Parquet, exact).

## Outstanding work
Next: dev selective reads (sweep_dev5), FROZEN.md, holdout (logs, telemetry: arms obj/append/locallog/rewrite, A/A pin vs
cand obj), holdout layout lab, compat receipts (pin binary on candidate store, bundle), report.
