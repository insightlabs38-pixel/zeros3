# F49 state

Status: active
Owner token: 5ce299fb95f725d924e93b472f3b5380
Lease: held until 2026-12-22T16:44:45Z (renewed 2026-12-22T15:29:45Z by owner token); renewed every 45-60 min while active.
Branch: audit/f49-ordered-stream-storage, directory testing-harnesses/audits/F49 only. Branch base 71678f1da (audit base used by F31-F48).
Engine pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 COMPLETE and integrated; latest closed
published research/next at claim). Partially qualified as recorded by F48 (fast passed on a4ea67b8 same engine blob; authority
exited 1 on two test-only failures, gate not rerun). DF132-DF135 branches are active (not closed), not used.
Predecessor: F48_COMPLETE 2626992be on audit/f48-fenced-publication-recovery, lease released 2026-12-22T14:42:07Z,
author/committer insightlabs38-pixel; verified 2026-12-22T14:44:24Z.

## Checkpoint (dev, 2026-12-22 ~15:20Z)
- Data (not in repo, scratch /home/user/f49data): NAB numenta/NAB@ea702d75 data/, loghub logpai/loghub@dd61d095 *_2k.log,
  elastic/examples@6d86454e Common Data Formats/{apache_logs,nginx_logs}. Split frozen before any measurement:
  dev = loghub Apache HDFS Hadoop Linux OpenSSH Spark Zookeeper BGL + elastic apache_logs; NAB realAWSCloudwatch, realKnownCause.
  holdout = loghub Android HPC HealthApp Mac OpenStack Proxifier Thunderbird Windows + elastic nginx_logs; NAB realTraffic,
  realTweets, realAdExchange. NAB artificial* = synthetic control only.
- code/client (Go SigV4 client, arms obj|append|rewrite|locallog), code/drv/run_arm.py (fresh server per run, server CPU from
  /proc, alloc by st_blocks, online maintenance pass, exact restore, random 4 KiB ranges, offline gc+compact+repack, verify -deep).
- raw/dev/costmap-pin.jsonl: pin cost map. Settled bytes vs local-log floor 0.50 MB: obj per line 8.9 MB (18x), per 16 lines
  1.23 MB (2.5x), per 256 lines 0.57 MB (1.15x); overwrite-in-place retains every version (17.8 MB).
- patches/wip-append.diff: candidate PutObject append (x-amz-write-offset-bytes), unarchived extend commit, bounded
  provisional pieces, digest-state cache. Builds; smoke exact. Not yet tested or measured.
- Finding: journal frames are permanent (~76 B per commit sealed); no journal truncation exists.

## Outstanding work
Next: dev sweep 2 (code/drv/sweep_dev2.sh, candidate binary), profile append CPU, focused tests, telemetry streams,
selective frame lab, freeze plan, holdout, report.
