# MA3287: Multipart root capture versus real signed writes

On the DF97/98 experimental engine, capture a 32,768-session
in-memory inventory while making 40 real signed UploadPart
replacements per lane. The shape adds aliases of a verified part
to isolate inventory size; these rows are not 32,768 durable PUTs.
A fixed 2 ms schedule avoids counting a blocked writer as fewer
requests. Check every 200/ETag, exact captured-root envelope and
instrumented capture/commit event counts. 1,280 ordinary and 640
race writes passed.

Median ordinary p95 over four repetitions, milliseconds:

| Occupancy | Stock before | Detached growth | Exact reserve | Stock after |
|---|---:|---:|---:|---:|
| Sparse signed scheduled | 15.92 | 2.42 | 2.84 | 10.80 |
| Dense signed scheduled | 17.11 | 14.94 | 11.01 | 17.32 |
| Sparse capture hold | 17.79 | 3.35 | 3.92 | 14.12 |
| Dense capture hold | 19.36 | 16.29 | 12.47 | 19.44 |

Sparse growth had a 505 ms scheduled outlier; the exact reserve
sparse cases all stayed below 3.7 ms ordinary. Dense reserve is
promising ordinary but the instrumented race timing did not
transfer, with a dense reserve run exceeding 300 ms. Commit-stage
lock wait hovered near 70–80 ns ordinary across all variants and
therefore does not explain the scheduled-tail change. Earlier
requireUpload checks take the same mutex before ingest; MA3295
measures that point and captures GC and client backlog separately.
Do not select a default from these metrics.

[Ordinary receipts](raw/focus.log) and [race receipts](raw/race.log).
