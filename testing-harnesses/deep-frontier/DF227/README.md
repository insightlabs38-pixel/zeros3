# DF227: a consumer of a stream whose state and position are one generation, resumed, checked, moved

Integrator of DF224-DF227 (integration and gates: last sections). Baseline research/next a2580d87 (DF220-DF223, engine ac32978f). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF177, 179, 188, 196, 203, 204, 214, 219, 223 and the current source; Kafka's documentation
(delivery semantics, consumer offsets, transactions) as the contract to compare with. The Nexus paper's host was not reachable from here: not read. perf-book was not consulted.

## What was missing (cost map on the pin)
- A stream (DF177) is read by time, series or pin. **A reader that builds something from it had no position**: it read everything again, or kept an offset
  somewhere that nothing tied to what it had built. Retention could drop what it had not read without anyone noticing.
- Kafka's answer, offsets committed beside the output (exactly once only with a transaction over both), has no counterpart for state kept in a store.
- Captures (DF179) move a stream and a tree together, but nothing said that the tree was the state of that stream at a place in it.

## What was built (zeros3.go 16zj9; OPERATIONS "Consumers of streams")
`zeros3 consume run | show | check`, Go `Consume`, `CheckConsumer`. No store format, feature, route, root kind or record is new.
1. **State and offset are one generation of a file tree**: `state/SS.jsonl` (latest line or tombstone per key, by key), `ids/SS.txt` (applied operation IDs,
   appended), `progress.json` (source, stream ID, rule, origin, offset, the last line read, gaps, counts). Published by a typed-root transaction (DF204) that
   expects the head: a stale run is refused, a crash leaves the one before or the one after.
2. **Three promises kept apart**: reading at least once (nothing acknowledges reading), application idempotent (once per offset; with `-id` once per operation
   ID wherever it is sent again; `-order time` makes late lines inert), publication atomic.
3. **Continuity**: the stream is named by its catalog's first line and place; the last line read is read again and compared. A stream made again under the
   name is refused; a gap left by retention stops the run, `-resync` notes it (`check` then refuses).
4. **Independent replay**: the same bytes from the same origin give the same state files, byte for byte, however many runs, stops and servers. `check` replays and compares.
5. Reads go through the tree's S3 names and publication through transactions, both served below an owner's prefix: there the tree becomes the owner's.

## Lab (code/lab.sh, code/gitevents.py, code/check.py; raw/lab.txt; one run, wall s)
Producer: django's first-parent history as one event per changed path, appended to a stream: generation 1 to 2024-01-01 (144,001 lines, 32.6 MB), generation 2
to 2025-01-01 (3,044 lines) plus 2% of generation 1 sent again (5,924 lines, 1.3 MB). Consumer: the latest change of each path. Independent check: check.py
against git itself (ls-tree, log newest first), not the producer's order.
| route to generation 2 | wall (3 interleaved; A/A) | read | requests | sent |
|---|---|---|---|---|
| **state of generation 1 + suffix** | **0.35-0.39 s** (0.39 / 0.39) | **1.37 MB** | 25 | 2.96 MB, 511 files |
| a new consumer from offset 0 | 2.52-2.66 s | 34.2 MB | 528 | 19.0 MB, 3 generations |
| `consume check` (replay from 0, compare) | 2.3 s | 34.2 MB | - | - |
- **Exact**: 0 wrong of 11,388 paths (generation 1), 11,498 (generation 2: 6,870 live), 11,797 at the second server. Controls fail as they should: without
  operation IDs the resent lines are applied again (1,692 paths wrong); ordered by author time, 216 are (8,745 lines are late in a first-parent history).
- **Moved**: capture of the stream's bucket and the tree 0.03 s, `capture send` 0.2 s, stream put back 0.04 s; at the second server 9,101 more lines went on
  from the captured offset in 0.58 s (2.0 MB read), and check and git agree.
- **Retention** to 8 MB of closed segments: the consumer at its end ran in 0.01 s (5 requests); its fork at generation 1 (offset 15.0 MB) was refused,
  with -resync it noted the gap [14,997,926, 25,166,470); a new consumer began at the start 25.2 MB and checks equal from there.
- **Byte-time**: the rebuild route needs the whole stream kept (34 MB, growing); this one needs the suffix after the slowest consumer and the state, 14.4 MB.
- **Measured negatives**: of the state's 14.4 MB, **11.7 MB are operation IDs** (147,045, kept for ever); entries are 2.7 MB. A suffix of 5,924 lines spread
  over all paths changed 255 of 256 shards, so publication sends about 500 bytes per event, and all state shards each time.

## Proof (raw/tests.txt)
`TestDF227Consume{Exact,CrashAndFence,GapAndSource,Transfer,Owner}`: a separate model of the rule over random lines (late, duplicate, deleted, not JSON, no key),
both orders, runs that stop anywhere and publish every few lines, with appends between; many runs vs one run byte for byte; a crash before publication;
a stale run refused; retention gap refused and noted; a stream made again under the name; capture, send, restore and go on; a fork; another owner refused.
Normal, race and retire-all.

## Limits
- One rule: latest line per key (JSON fields), tombstones by a field's value. IDs grow without bound. A line is believed in the open segment's unindexed tail, as by every reader.
- A consumer follows one stream at its name; a stream restored under another name is another stream. Generations accumulate (no `keep` in a transaction).
