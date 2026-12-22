# F49 frozen plan (written before any held-out run)

Pin 7d140c33 (research/next). Candidate: patches/0001-0003 (append; engine blob b04adc63), built once as zeros3-cand;
pin built as zeros3-pin. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback, nothing else running during measured runs.

## Held-out inputs (fixed before measurement, never used in dev)
- ho-logs: loghub Android HPC HealthApp Mac OpenStack Proxifier Thunderbird Windows (*_2k.log, logpai/loghub@dd61d095) and
  elastic nginx_logs (51,462 lines, elastic/examples@6d86454e; jittered and late timestamps as published). 9 streams.
- ho-tele: NAB realTraffic, realTweets, realAdExchange (numenta/NAB@ea702d75), each family merged by time into one stream of
  'timestamp,series,value' lines (code/lab/records.py; authentic values, constructed interleaving). 3 streams.
- Synthetic control only: NAB artificialNoAnomaly (labelled synthetic; not scored).

## Arms (equal acknowledgement: a batch is acknowledged only once durable)
obj = one object per batch (If-None-Match *); append = candidate x-amz-write-offset-bytes, 8 MiB roll; locallog = local file
fsync per batch plus sealed 8 MiB segment objects (local durability only until sealed: a different failure domain, the
floor); rewrite = whole segment re-PUT with If-Match, 1 MiB roll, keep-versions 0; pin-obj = obj on the pin binary (A/A).
Batches 1 and 16 records (3 rounds, arm order rotated per round), 256 records (2 rounds). Selective reads: batch 16, append
and obj, client block directory of 64 KiB (code/lab/mkqueries.py), frozen mix per stream of 8 x {time1pct, time10pct, series,
series10pct}, cold engine (fresh server on the settled store) then warm. Settled = offline gc + compact + repack -recompress.

## Hypotheses and bars (dev values in brackets)
- H1 settled bytes: append/obj <= 0.50 at batch 1 and <= 0.75 at batch 16, on both held-out specs [logs 0.28/0.60, tele 0.21/0.42].
- H2 restore: append ordered restore GETs equal its segment count; restore wall <= 0.2x obj at batch 1 and 16 [0.004/0.06].
- H3 ingest cost: append server CPU <= 1.35x obj and ack p99 <= 1.5x obj at batch 1 and 16 [CPU 1.18/1.25; p99 1.13/1.17].
- H4 exactness: every stream exact in every arm and round; verify -deep 0; range and selective checks 0 bad.
- H5 selective reads (native): same bytes as obj; append requests <= 0.05x obj; query p95 <= 0.2x obj, cold and warm
  [requests 0.016/0.0013; p95 0.04/0.03].
- H6 layouts (lab, exact): on ho-tele hybrid single-series fetched <= 0.33x ordered with stored <= 1.10x ordered; on nginx
  (2,660 client-IP series) series layout stored >= 1.5x ordered; time1pct fetched: ordered <= hybrid on every ho stream with
  more than one series [dev tele hybrid series 0.17x, stored 0.92x; apache series stored 2.1x].
- A/A: pin-obj vs cand-obj at batch 16: settled within 2%, server CPU within 15%.
- Reported without a bar: transient ingest allocation (append's known cost), online allocation after one pass, journal
  share, locallog floor, Parquet/zstd comparators, rewrite arm.
A failed bar is reported as failed; no bar is moved after the held-out run.
