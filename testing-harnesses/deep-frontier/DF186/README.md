# DF186: budgets for scopes of the namespace

Baseline research/next a0aeb32a (DF180-DF183, engine dcbaf793). Contributor of DF184-DF187. MB = 10^6 bytes. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback.
"Atlas" is in no branch. Used: audit F51 (patch 0002 is ported and extended), DF26, DF170, DF180-183, the current source. perf-book was not consulted.

## What was missing
The pin has one free-space floor and one FIFO of upload slots for everybody. Nothing limits what a bucket holds, and 32 bulk uploads leave a client of 4 KiB objects 9 PUT/s.
F51 proposed quotas from a periodic scan, with an overshoot of one interval. Ceph RGW (`rgw_quota.cc`: cached statistics with a TTL) and MinIO (`bucket-quota.go`: cached usage)
decide that way; HDFS charges a full block before it is written. Here one process orders all commits, so the account can be exact.

## What was built (zeros3.go, section 16zn; `slotGate`; docs/OPERATIONS.md)
`serve -budgets FILE`, `zeros3 budgets status|check`, `GET /_zeros3/v1/budgets`. Scopes are buckets, key prefixes or `*`.
1. **Usage is derived, not stored**: summed from a consistent view when attached, then changed inside the commit's critical section. No format change, nothing to recover.
2. **A body reserves before it is read; its commit turns the hold into usage in one step.** Usage and holds together never pass a limit. A multipart upload whose parts were taken always completes.
3. **403 `QuotaExceeded`** if committed bytes leave no room, **503 `SlowDown`** if only uploads in progress or an old measurement do. What does not grow a scope always works.
4. **Five limits**: bytes, objects, retained bytes (with history), staged parts, and unique bytes. The last is a scan's result plus everything committed since, so there is no overshoot;
   scans run only when that bound leaves no room, for at most a tenth of the time.
5. **Upload slots** go to the waiting scope with the fewest for its weight, by bucket without a policy; `max_uploads` and `reserved_uploads` are optional.

## Results
Bulk writers beside small tenants, `-maintenance gc` every 3 s, medians (raw/fair.jsonl; 4 runs, held out 3; pin and pin again are the A/A). small: op/s and p99; bulk: MB/s of all bulk lanes.

| | small | p99 | bulk | reads op/s | peak MB | held out: small | p99 | bulk | reads |
|---|---|---|---|---|---|---|---|---|---|
| pin / pin | 9.0 / 9.2 | 694 / 699 ms | 484 / 465 | 158 / 202 | 188 / 186 | 18 / 17 | 747 / 854 ms | 435 / 416 | 50 / 44 |
| new, no policy | 24 | 513 | 443 | 246 | 187 | 76 | 255 | 468 | 54 |
| 2 slots reserved | 49 | 196 | 460 | 195 | 178 | 110 | 176 | 453 | 58 |
| and bulk capped at 4 | **204** | **56** | 421 | 862 | 140 | **172** | **110** | 450 | 78 |

- The cap costs bulk 13% against the pin in the first set and nothing in the held-out one, where a second bulk scope took the slots. The capped scope alone fell from 296 to 196 MB/s there.
- **Accounting**: 4 KiB mix, 16 clients, medians of 4: pin 13 580 and 13 747 op/s, new 13 662, with budgets 13 308 (-2 to -3%, inside the spread of single runs, 12 363 to 14 195).
- **Attach**: 400 000 objects add 0.1 s and about 40 MB to the start. **A scan for unique bytes** of them takes 1.9 s and lifts the peak from 65 to 492 MB: use it knowingly in large stores.

What a limit admits of real data (raw/versions.jsonl; every store passed `verify -deep`):

| limit | 40 revisions of zeros3.go under one key, 317 MB, limit 40 MB | held out: 3 forks of 700 Go files, 41 MB, limit 15 MB |
|---|---|---|
| `max_retained_bytes` | 5 versions, 38.5 MB; store 11.2 MB | 15.0 MB; store 14.5 MB |
| `max_unique_bytes` | all 40, 317 MB; unique 31.9, store 32.0 MB; 38 scans | 21.5 MB; unique 15.0, store 15.7 MB; 31 scans |

## Found on the way
- **A full scope could stay full for ever.** A pass prunes, then marks; versions retired in between waited for the next write to start another pass, and a full scope has none. 3 of 60 loaded runs hung.
  A pass that pruned is now idle only if nothing was journaled between the plan of the prune and the mark.
- Unique bytes first followed the scan's observer, which names the bodies that serve an object and list nodes. In retire-all mode that counted twice. They now follow manifests, so maintenance does not move them.

## Alternatives
Separate stores isolate too, but F51 measured 2.4 to 39% more bytes and twice the idle memory. A stored counter would need repair and a format. A digest index per scope would make unique bytes exact at each PUT, for about 40 bytes
of memory per chunk and scope (F51's estimate); the bound does without. Waiting for room instead of 503 would hold connections for a chance that seldom comes.

## Limits
- One credential: policy among trusted users, not isolation. Volumes, file trees, streams, manifests, journal and garbage are charged to nobody; the free-space floor stays the guard of the disk.
- Native sync sends chunks before its commit is checked, so those bytes travel in vain; they are garbage until collected. A snapshot imported from elsewhere enters unique bytes at the next scan. Offline commands are not limited.
- The bound of unique bytes can miss the open chunk of an object that is appended to while a snapshot or copy keeps its earlier state, until the next scan.
- Contention for CPU and disk is not divided, only slots. Reads have no slots. Synthetic tenants, one host, page cache warm.
