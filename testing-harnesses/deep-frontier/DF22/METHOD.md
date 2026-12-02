# DF22 method

## What is measured, and where

All remote measurements use an in-process ZeroS3 server as a **generic
S3-compatible endpoint** (SigV4, ranged GET, multipart, ListObjectsV2,
ListMultipartUploads). No real cloud endpoint was available or used:
real-cloud validation is NOT RUN. Results are local S3-compatible
measurements under a controlled network simulation, not WAN or production
S3 measurements.

The simulated network (`df22Net` in `zeros3_df22_bench_linux_test.go`) is a
reverse proxy between the store and the endpoint:

- **Latency:** each request waits one RTT before it is forwarded. This is
  request propagation plus the response's first byte. Connections are kept
  alive, so no TCP/TLS handshake is modeled.
- **Bandwidth:** request bodies and response bodies each pass a shared token
  bucket at the link rate (one bucket per direction), byte by byte in 32 KiB
  slices.
- Counters on the proxy give request counts and bytes on the wire; the
  engine's own `remoteStats` give GETs, bytes and cache behavior.

Replication lanes put one such proxy in front of each peer; the relay pays
the RTT on every request to either side.

## Workloads

- **Synthetic history (development and sweep):** four families, six versions
  each, 6 MiB of random bytes per first version, four 32 KiB overwrites and
  four 8 KiB insertions per later version. Each version is a PUT, so it
  forms an arrival pack holding its new chunks; later versions read chunks
  from every earlier pack.
- **Authentic histories:** DF20's pinned version histories (`fixtures.tsv`,
  `dev` for development, `holdout` for one frozen confirmation), fetched and
  SHA-256 checked by DF20's `fetch.py`.
- **Read operations:** every object whole; 100-150 random ranges of 4 KiB,
  64 KiB and 1 MiB; a Zipf (s=1.2) hot-object workload of 64 KiB ranges.
  Each cell opens the store afresh, so the page cache starts cold.
- **Open:** N objects of 300 KiB, each its own arrival pack (segments off),
  all offloaded as separate objects.
- **Sizing:** authentic histories ingested in release order across
  families, offloaded under each grouping policy, pruned to the last two
  versions, collected after GC.

## Configurations

`naive` turns the page cache and read-ahead off: every logical `ReadAt` is
one exact ranged GET, i.e. DF21's zero-gap coalescing model executed for
real. `cache` adds the page cache. `default` adds GET read-ahead with gap
merging. The sweep varies one tunable at a time from the default.

## Limits

One host, loopback, in-process servers: CPU numbers include the endpoint
and the proxy. No packet loss, jitter or handshake cost is modeled. Process
kills are simulated by panics at named hook points, not by power loss.
