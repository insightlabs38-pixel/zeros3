# DF226: a stream consumer goes on exactly where it was, in any copy, across tiers and retention

Contributor slot 3 of DF224-DF227 (DF227 integrates and runs the gates). Pin research/next a2580d87 (DF220-DF223, engine ac32978f). Engine of the candidate: zeros3.go 15d1bb45.
Host: 4 vCPU, 15 GiB, ext4, loopback, Go 1.27.5. MB = 10^6 bytes. Read: Kafka tiered storage (4.4 operations page), Iceberg branch and tag retention, Nexus (FAST27 prepublication).

## The gap (DF177, DF164-167, DF179, DF181 and the current source)
A DF177 stream had pins and retention but no consumer: no read from an offset, no kept progress. A consumer could read everything again and drop what it had, or read `-from TIME`,
which repeats lines and loses late ones (below). Retention knew pins only, which hold for good. Nothing let a consumer's place be checked in a restored copy or on another server.

## What was built (zeros3.go 16zh read path, new section 16zh2; no store format, route, feature or root kind)
1. **Receipts.** A place is an offset at a line start, plus a proof of the bytes before it: segment, index frame link where whole frames end, SHA-256 of the bytes after them. The chain starts
   from the stream's header, so the receipt belongs to one stream. It is kept in the consumer's file (replaced whole and synced) and as `STREAM/consumers/NAME` on the server (If-Match, only forward).
2. **The read proves it on its way.** A read from a place takes the frame link from the index it reads anyway, hashes the bytes up to the place, and writes no line after the place until both match.
   Lost or short indexes: proven by the bytes. Refusals by name: expired (retention dropped it), ahead (the copy lacks what was taken), diverged (other bytes, same id), other stream.
3. **`zeros3 stream consume`**: to the end, acknowledging at frame ends about every `-every` bytes. Delivery: `-o FILE` is exact (file synced first, cut back to the receipt's length on resumption);
   standard output is at least once. `-resync earliest` goes on from the start and counts the gap; `-fallback` reads the dropped part from another copy, checks that the two meet, goes on here.
4. **Holds with leases** (`-hold D`, at most 720 h): an empty pin `consumer/NAME/until/TIME` at the consumer's segment, renewed as it reads. Retention ignores an expired one and removes it in the same
   append (several rows in one append). Older clients see a pin and keep it for good. `stream consumers` (places, lag, holds), `stream release NAME`.

## Results (raw/lab.jsonl, raw/lab-summary.txt; 3 rounds of resume, replay, time, resume, a fresh server per arm; medians)
Workloads: this repository's history as event lines (code/gitlog.sh, 10.1 MB, 144,633 lines) and a synthetic stream with late, repeated and continued lines (4.2 MB). Consumers 10% and 50% behind.
Tiers: local; packs offloaded to a ZeroS3 remote behind 10 ms per request; a local store with the consumer 10 ms from the server.

| gitlog | resume: requests, data MB, remote MB, ms | read all again, drop the start | `-from` the last record's time |
|---|---|---|---|
| local, 10% behind | 6, 1.09, -, 6.6 | 18, 10.13, -, 13.5 | 5, 1.02, 30: **8 lines twice** |
| local, 50% behind | 11, 5.15, -, 16 | 18, 10.13, -, 18 | 11, 5.08, 67: 1 twice |
| remote tier, 10% | 6, 0.17*, **0.016**, 24 | 18, 1.54*, **6.33**, 73 | 5, 0.16*, 0.016, 49 |
| remote tier, 50% | 11, 0.66*, **2.08**, 45 | 18, 1.54*, 6.33, 77 | 11, 0.65*, 2.08, 80 |

\* compressed on the wire (the reader is slow to answer). Synthetic: the same shape; `-from` **misses 682 and 2,633 late lines**. Every resume was exact (output = stream from the place).
- **Proving inside the read** (A/B by counts, deterministic: raw/lab-separate-proof*.txt was the first build that proved before reading): 7 to 6 and 13 to 11 requests, index read once
  (6.5 to 3.2 KB, 19.3 to 11.2 KB), proof bytes 73-84 KB to 0. Timing of that A/B was not interleaved; on loopback it is within noise.
- On the far link (10 ms) a small lag costs 6 round trips: 62-65 ms against 72 for reading 10 MB again compressed. The gain there is bytes and exactness, not time.
- A/A of resume within rounds: 5.6-7.1 ms (local, 10%), 22.9-25.6 ms (remote, 10%). One local 50% sample was 28 ms (the rest 12.5-14.4).
- Acknowledgements, 10 MB taken whole with a hold: 3 (every 4 MiB) or 11 (every 256 KiB: they fall at piece ends, at most 1 MiB apart); 29 or 37 requests against 18 for a plain read;
  the catalog grew 602-607 bytes (hold rows). A consumer that stopped at the first segment end kept 4.2 MB of closed segments from retention; 2 h later, its 1 h lease over, retention would drop 8.4 MB and the hold.

## Costs and limits
- The proof is as strong as the segment holding the place: a copy that diverged earlier and is identical from that segment on would pass. At the stream's start only the id is checked.
  A fallback meets this copy where retention left it: by the mark the first line goes on with, and by equal rows of segments both have.
- At least once is the default for writers; exact only for a file the consumer keeps with its receipt. Two consumers of one name: the second stops at its first acknowledgement (after it wrote it).
- Leases are judged by the clock of whoever retains. No consumer group, partition or rebalancing; one reader per name. The receipt does not travel across a fork of the stream with a new id.
- Stream bytes in small-object segments are not tiered until sealed packs; the cold test sets small segments (`segTargetBytes`). One host, modeled links, no external cloud cost.

## For DF227
Taken: section 16zh2 (after 16zh), commands `stream consume|consumers|release`, objects `STREAM/consumers/NAME`, pin names `consumer/NAME/until/TIME`, `StreamStats.proof_bytes`,
`StreamRetention.expired_holds`. Changed shared code: stream read/plan/pieces/emit/openPieces/retain (16zh), `streamFrames` marks frame ends. Go API: `streamClient.consume(ctx, StreamConsume)`,
`StreamCursor`, `StreamQuery{After, Until, Every, Progress}` (a read between places, told of places as it goes). Independent of DF224's feed: a feed could take the same receipt shape (an id, a
place, a proof of what is before it). Source map and producer source regenerated here; test costs not (raw/tests.txt has the times). **No gate was run**, by assignment.
