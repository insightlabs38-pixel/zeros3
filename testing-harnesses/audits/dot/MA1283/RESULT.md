# MA1283: foreground signed ranges rule out blanket overlap

Same 15 MiB offload and separate origin as MA1277. A different warmed
store in the offloader's process serves a paced signed 4 KiB read every
millisecond. Two Go workers, six interleaved pairs per lane; 4,800
foreground responses and 24 post-offload ranges were exact. Scheduled
latency includes delay before a sample gets CPU; service latency starts
once the client actually begins the request.

| Origin lane | Offload median, late → overlap | First 50 ms foreground p95, service | First 50 ms foreground p95, including scheduling |
|---|---:|---:|---:|
| Undelayed | 98.86 → 67.22 ms | 347 → 521 µs | 3.35 → 9.76 ms |
| +3 ms per origin request | 123.04 → 79.94 ms | 265 → 323 µs | 1.27 → 2.99 ms |

Foreground figures are medians of each arm's six per-round p95s,
restricted to the same first 50 scheduled samples with active offload
in every arm. Scheduled p95 worsened in five of six delayed pairs and
split three-three in undelayed pairs, with large undelayed outliers in
both directions. The longer fixed 200 ms window included post-completion
samples and diluted the service penalty but not all scheduling impact.

The linked raw logs preserve all foreground samples and phase data.
This is a co-located synthetic stress lane, not an infrastructure SLA.
Keep the late path as the baseline; faster maintenance alone does
not justify selecting unprotected overlap. Test a cooperative worker
or low-load admission separately; do not conflate them.
