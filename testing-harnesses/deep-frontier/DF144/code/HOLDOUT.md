# Held-out run, written before any input was fetched

Real server, real client (DF143's, unchanged), one record per append: the workload DF143 left with 7.6 of 8.66 settled MB in
the journal. No stream below was used by F49, DF143 or a DF144 decision. Each is the first 2 MiB (whole lines) of:

| stream | source | kind |
|---|---|---|
| events | data.gharchive.org/2020-06-01-3.json.gz | wide JSON event log |
| access | www.secrepo.com/self.logs/access.log.2018-01-15.gz (and the following days until 2 MiB) | HTTP access log |
| ghcn | www.ncei.noaa.gov/pub/data/ghcn/daily/by_station/USW00014922.csv.gz | short telemetry rows |

A source that cannot be fetched is named as missing, not replaced after seeing results.

Arms: pin, DF144 twice per round (A/A). Batches 1 and 16. Four concurrent streams at most, 8 MiB roll, three rounds with
rotated order; then the driver's own maintenance and offline settle. Kept only if every stream restores exactly and deep
verification passes; ingest writes, CPU and ack latency are compared against the A/A spread.
