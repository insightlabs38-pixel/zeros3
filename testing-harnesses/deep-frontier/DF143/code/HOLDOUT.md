# Held-out inputs, written before any of them was fetched

None was used by F49 or for a DF143 decision. Each stream is the first 2 MiB (whole lines) of:

| stream | source | kind |
|---|---|---|
| events | data.gharchive.org/2015-01-01-15.json.gz | wide JSON event log |
| auth | www.secrepo.com/auth.log/auth.log.gz | syslog |
| climate | storage.googleapis.com/tensorflow/tf-keras-datasets/jena_climate_2009_2016.csv.zip | 14-column telemetry |
| ghcn | www.ncei.noaa.gov/pub/data/ghcn/daily/by_station/USW00094728.csv.gz | short telemetry rows |

A source that cannot be fetched is named as missing, not replaced after seeing results.

Arms: pin with one object per batch; F49 ported to the pin; `tail` (this engine, but every append rewrites the whole
open chunk: the simplest native form); DF143, run twice per round for A/A; DF143 with one object per batch (negative
control against pin). Batches 1, 16, 256 and mixed (1 1 4 1 16 2 64 1 256 8, repeated). Four concurrent streams, 8 MiB
roll, three interleaved rounds with rotated order. Measured: bytes the server hands to the disk while ingesting
(/proc io write_bytes), allocated bytes after ingest and after settling, server CPU, ack p50/p99, restore time and
requests, 100 random 4 KiB ranges per stream, deep verification, exact restore.

Kept only if every stream restores exactly and verifies, DF143 writes less than F49 and `tail` at batch 1 and 16, settled
size is within 5% of F49, and the negative control stays inside the A/A spread. Timing differences inside the A/A spread are not claimed.
