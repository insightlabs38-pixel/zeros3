# DF147: small writes that share commits, and group integration

Three things kept concurrent small writes from sharing work. Each is changed in the server, and no stored format changes.

- **Slots no longer bound a commit group.** An append kept its ingest slot (16 on this host) through the fsync, so one
  barrier never carried more than 16 appends, however many streams waited. It now gives the slot up once its body is in
  memory, as a PUT does. Bodies held that way are bounded to 64 MiB; beyond that, appends keep their slots as before.
- **A leader waits for clients that are coming back.** Clients that wait for replies split in two halves that take turns, so
  each request sat through most of two barriers. When a barrier takes 1 ms or more, the leader looks at how requests arrived
  after the last releases and waits only if that saves at least twice what it costs those queued: at most half a barrier or
  10 ms. PostgreSQL recommends the same half as a fixed `commit_delay`; here it is measured, and a lone client never waits.
- **Several appends of one stream under way.** An append can name the one it follows (`X-Zeros3-Append-After`). What arrives
  during one commit becomes one root: one manifest and one journal frame. Each reply has its own size and ETag. An append
  never lands behind another writer's bytes, even of the same length. Discovery announces `append_window`; `zeros3 append`
  keeps up to 8 full batches under way and settles lost replies by id.

Also: a root that an append replaced leaves the manifest cache, which halves server memory in append workloads.

## Results

Held-out inputs, rules fixed before fetching (`code/HOLDOUT.md`); medians of three interleaved rounds; pin A/A in between;
every table in `raw/holdout.md`. "+5 ms" adds 5 ms to every fsync: a **synthetic** stand-in for a slower device.

| | pin (A/A) | DF147 |
|---|---|---|
| 64 streams: acks/s, p50 / p99 ms, CPU us | 9322 / 9196, 6.5 / 12.1, 166 | **14821**, 3.9 / 10.9, 120 |
| 256 streams | 8634 / 8488, 29 / 44, 178 | **18430**, 12.7 / 32, 107 |
| 64 streams +5 ms | 1238 / 1228, 52 / 57, 270 | **5291**, 10.4 / 22, 150 |
| 256 streams +5 ms | 1226 / 1235, 204 / 220, 275 | **12100**, 20.5 / 37, 114 |
| 64 PUT clients +5 ms | 4424 / 4403, 14.5 / 19.0, 132 | **5889**, 9.7 / 21.1, 114 |
| 16 PUT clients +1 ms | 3429 / 3504, 4.5 / 7.3, 215 | **4394**, 3.4 / 7.0, 165 |
| 64 streams, 1500/s arriving evenly, +5 ms | falls behind, p99 714 | keeps up, p99 29 |
| one stream, 1 / 16 under way | 1239 / not possible | 1184 / **8021**; 5997 / 1476 bytes written per ack |

- PUTs without added delay (1 and 64 clients), 16 append streams, and 200 KB PUTs beside 32 streams: within the A/A spread.
- 1500 PUT/s arriving evenly, +5 ms: p50 12.3 instead of 11.9 ms, p95 20.2 instead of 26, p99 27 instead of 35.
- 159 runs, no failed request, 8185 objects read back exactly.

Costs and limits:

- **A lone append stream uses 3 to 8% more CPU**, and its latency stays inside the spread. The heap is smaller, so the
  collector runs more often (53 instead of 31 times in 2 s); in process an append takes the same time. This is outside the
  rule set for controls; it was kept for the memory (27 instead of 33 MB here, 51 instead of 87 at 64 streams).
- At 64 PUT clients +5 ms the gather lowers p50 by a third and raises p99 by about 2 ms.
- **A producer that can join its records itself should.** 16 records per append reach 14000/s at 60 us each; 16 separate
  appends under way reach 8021/s at 169 us.
- One stream with a small window on a slow device still splits in two turns: the gather works between objects, not in a lane.
- Allocated bytes per ack look 7 to 22% higher in the tables from 64 streams on, because a run of fixed length gets more
  appends into each object and so longer manifests. At equal acks (256 streams, two rounds) they are 1% lower, and 25% less
  is written.
- Three rounds on one virtual machine. Crash cases are process kills, not power loss.

Checks: `raw/tests.txt` (named tests in both storage modes, the lane under the race detector).
