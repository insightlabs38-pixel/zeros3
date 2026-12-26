# DF205: views, the right to read one state of an application for a time

Contributor slot 2 to DF207, which integrates and runs the gates. Pin research/next ae0cc03a (DF200-DF203, engine 9cb43f34). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF140, 149, 161, 163, 178, 179, 182-184, 197, 201 and the source; CephFS snapshots and Iceberg's snapshot references for lifecycle and rooted identity. The earlier
"view algebra" study is in no branch I could find; dot's study 1180 (common instants) agrees with what DF179 does. perf-book was not consulted.

## What was missing (read from the source at the pin)
- A capture is one instant of many roots, but **nothing keeps its members while they are read**: `retain`, `prune` or a deletion breaks it. Holds last two minutes, are per root and end with the process.
- Each kind is read through another interface, and an object in a snapshot only by its description and whole chunks. A consumer of a server's capture has to fetch an archive of all of it first.
- Without a capture every consumer pins the heads itself, one after the other, which shows states that never were (40 of 40 in DF179).

## What was built (zeros3.go 16zx; ARCHITECTURE, OPERATIONS, PROTOCOL "Views")
1. **A view is a lease on a cut**: members at one instant, those of a capture, or named generations. `cut`, a SHA-256 over names, IDs, generations and commitments, is the state's identity; the view's UUID is the session's.
   Roots, packs and caches stay apart from both. Views with one `cut` show the same bytes; one that cannot give a member has ended as a whole.
2. **Any S3 client reads it** as the bucket `view-UUID`: objects, files of trees and volumes (`NAME.img`) with lists, ranges and conditions. `view/read` takes 4096 ranges of any members in one request, `view/extents` tells the holes.
3. **Nothing is published for it.** Generations are pinned under the locks that make the instant; a volume in use gives one of its writer's own checkpoints. A bucket gets a snapshot by its change log, or shares one that a view made of the same content.
4. **The lease is durable** (`views/ID.json`, no root): it holds after a restart, for commands on the stopped store and through a live move of the store, and names what is made before it exists, so a crash leaves nothing.
   Its time is written ahead, once per ttl at most, not per read.
5. `zeros3 view open|run|ls|cat|copy|renew|end|list|show`. `run -- COMMAND` opens, renews and ends. `copy` restores a running server's capture. `-max-age` and `VIEW` share a cut between consumers. An owner sees its own views, at most 64 of a store's 256.
6. **Found on the way:** iterating over a scope catalog used the node format of file trees (nobody had done it yet).

## Held out (code/HOLDOUT.md, committed at 6e1a9deb6 before the fetch; raw/held.jsonl; medians of 3)
apiserver as objects, aws-sdk-go as a tree, pebble on a sparse ext4 image of 2 GiB (353 MB of content); all heads go to the next release once the state is fixed. 6609 files and 500 ranges equal the old release, every time.

| | 500 ranges of 4 KiB: view / pin | everything as files: view / pin |
|---|---|---|
| state fixed after | 12 / 17 ms | 10 / 17 ms |
| first right bytes | **15 ms / 2.2 s** | |
| wall | **0.054 / 2.2 s** | **0.91 / 2.2 s** |
| server CPU | 0.03 / 1.09 s | 0.64 / 1.04 s |
| sent | 1.4 / 353 MB | 350 / 353 MB |
| kept on the client's disk | 0 / 728 MB | 375 / 728 MB |
| more in the store after the end and gc | 0.035% / 0.035% | 0.034% / 0.033% |

The pin's way is capture, archive (uncompressed), restore, delete. One more round with the final engine agrees (raw/confirm.jsonl).

- **Missed: a view of 100 000 objects with 20 changed took 145 ms, 0.64 of a capture's 228; 0.2 was the bound.** The end of the last view took away the snapshot that the next one builds on. Now that of a prefix of 2048 objects or more stays
  for a minute: **3.3 ms against 236** (after the fact, raw/scale.txt). The first view of a prefix costs 190 ms; unchanged content 1.6 ms.
- GET and lists of 1000 through a view: 0.17 and 2.7 ms, the bucket itself 0.16 to 0.17 and 2.6.
- Another client while views open and end without a pause (raw/lat.txt, final engine): p99 of PUT 1.20 against 0.85 ms alone (1.4; bound 1.5; captures 1.73), p99 of GET 0.49 against 0.39 (1.3). p99.9 is up to twice as long.
- boto3, the AWS CLI and the pin's build on a store with an open view: raw/clients.txt.

## Proof
- A writer walks through four roots while 40 views open: each shows a state between two of its writes, by S3 and in one request, and the same after all heads went on, retention and online collection.
- Lists of a view against a real bucket with the same files, over 2800 combinations of prefix, delimiter, start and page size. This found a listing that never ended and one that began too late, both mine.
- Crashes at six points, restarts, expiry, damage and a later build's files; owners; a live move under readers; 10 tests, 10 s, both storage modes, race detector (raw/tests.txt).
- 46 planted defects are caught, eight of them only after tests were made stronger (raw/defects.txt).

## Limits
- A state is that of a crash of the server, as DF179 says; one server only. The clock of the host decides about time; after a stop longer than what was left, views are gone.
- Builds before DF205 serve the store but do not honor views, and their `handoff` and `protect` refuse it while `views/` exists.
- `view/read` is proved by the server. A client's own proof goes through commitments and `/_zeros3/v1/root`, for trees (`copy` does it) and volumes.
- A mounted tree's generation that a view held longest stays as an ordinary old one if the mount ended meanwhile. A volume's goes with its next writer.
- S3 names have no modes or links, volumes appear as whole files. No FUSE mount of a view. SIGKILL and hooks only, no power loss; one virtual disk.

## For DF207
- **Taken:** section 16zx, command `view`, `/_zeros3/v1/view`, `view/read`, `view/extents`, discovery `views` 1, bucket names `view-UUID`, header `X-Zeros3-View-Cut`, `views/` in the store. No store feature, format, journal record or root kind.
- **Shared code that changed:** `createSnapshot` is split (`takeScope`, `scopeTake.store`/`drop`); `captureCut` takes `view`; `captureCut.settle` waits for all; `pinRoot`; `listKeys` uses `keyList`, which any member can feed; `getReaderAt`, `getEntry`,
  `headEntry` answer GET and HEAD for any source. `writeVolumeError` knows `NoSuchKey` and `NoSuchSnapshot`.
- **DF204:** nothing here publishes. A transaction that wants a stable input can name a view's members and commitments. **A new deletion path** must respect `vols.readers` and `snapPins`, which is all a view relies on. A new kind of root needs a case in `viewRoot` and `viewDescribe`.
- The source map is regenerated (srcmap.py has a row). **Not regenerated:** producer sums (three TestDF45 tests fail until then), test costs (seconds in raw/tests.txt).
