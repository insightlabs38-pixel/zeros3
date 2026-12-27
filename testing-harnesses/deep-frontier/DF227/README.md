# DF227: consumers whose state and place are one generation, and the integration of DF224-DF227

Integrator of DF224-DF227. Pin research/next a2580d87 (DF220-DF223). Host 4 vCPU, 15 GiB, Go 1.27.5, loopback. MB = 10^6 bytes. Used: DF177, 179, 196, 203,
204, 224, 226 and Kafka's delivery semantics as the contract to compare with. The Nexus paper's host was not reachable: not read.

## What was missing
A reader that builds state from a stream (DF177) or from the store's change feed (DF224) had no place tied to what it built: it read everything again, or kept
an offset that nothing bound to its output, and retention could drop what it had not read unnoticed. Kafka's exactly-once needs a transaction over both.

## What was built (zeros3.go 16zj9; OPERATIONS "State kept with its position")
`zeros3 consume run | show | check`, Go `Consume`, `CheckConsumer`. No format, feature, route, root kind or record is new.
- **State and place are one tree generation** (`state/SS.jsonl`, appended `ids/SS.txt`, `progress.json`), published by a DF204 transaction that expects the
  head: a stale run is refused, a crash leaves the generation before or after. Reading is at least once, application idempotent (per offset, or per
  operation ID with `-id`; `-order time` makes late lines inert), publication atomic. The three are kept apart in the code and the docs.
- **A stream source** keeps DF226's receipt (proven, so a restored or copied stream is recognised and one made again is refused), publishes only at
  proven places, holds the stream with `-hold`, and stops at a retention gap (`-resync` notes it, `check` then refuses).
- **A feed source** (`changes:BUCKET/PREFIX`, or the whole store) starts from a DF224 snapshot, then applies puts, deletes, markers, version deletes,
  lifecycle expirations and DF204 root transactions (as `/tree/ID` entries); a fold of the feed (410) is refused unless `-resync`.
- `check` replays from the origin (stream) or brings the copy to a snapshot (feed) and compares every file byte for byte. Owner prefixes are served.

## Lab (code/lab.sh, feedlab.sh; raw/lab.txt, feedlab.txt; three interleaved runs each, independent checks against git itself)
- **Stream**, django history as one event per changed path (144,001 + 5,924 lines, 2% resent): to the new end **0.35-0.38 s, 1.44 MB, 7 requests** vs a
  new consumer 2.2 s, 34.2 MB, 53 requests. 0 wrong of 11,388 / 11,498 / 11,797 paths; controls fail (no IDs: 1,692 wrong; by author time: 216). Capture
  sent to a second server and continued (0.47 s, 0 wrong); retention gap refused, `-resync` noted [15,472,855, 25,166,470).
- **Feed**, the django tree at 2024-01-01 as 6,778 PUTs, then one transaction per commit: one week (26 commits) **0.057 s, 29.8 KB, 1 request** vs a
  snapshot rebuild 0.104 s, 1.69 MB; checkns.py vs git 0 wrong, incremental equal to rebuild.
- **Measured negatives**: a year of the feed (885 commits) takes 0.24-0.29 s against a snapshot's 0.10 s: reading and rewriting 255 of 256 shards costs
  more than the events save. Of the stream state's 14.4 MB, 11.7 MB are operation IDs kept for ever.

## Integration (one tree; allocations)
Merged DF224_READY caadbcf1 (16zs3 change feeds), DF226_READY f39101a1 (16zh2 consumers of streams), DF225_READY 1dbc2e6c (renumbered 16zh2 -> **16zh3**
state of a stream). Reconciled: DF225 and DF226 each added "read from an offset" to the same StreamQuery; DF226's (`After *int64`, proved) is kept and
DF225's state reads use it; DF227's stream path was rebased on DF226's receipts. Shared code changed: `changesFrom` takes optional counters (DF224).
Supplementary: DF224 versions, lifecycle and typed-root transactions in the feed are covered by DF224's tests and TestDF227ConsumeFeed (each as events,
applied and checked); DF225's live-graph discrepancy under concurrent publication is fixed in graphMark (snapshot cut) by DF225 and tested by
TestDF225GraphAuditSnapshotCut and TestDF204Readers on the combined tree. Maps, producer sums and 29 test costs regenerated once (unknown 7.9%).

## Proof and gates (raw/tests.txt, raw/gate.txt)
`TestDF227Consume{Exact,CrashAndFence,GapAndSource,Transfer,Owner,Feed}` against a separate model, normal, race and retire-all; the group's focused tests
on the combined tree pass. Gates, once each on candidate 4c1aa793: **fast PASS** (2990 pass, 292 skip, 0 failing, 296 s), then **authority
PASS** (retired 3469 pass, native 114 pass, 0 failing, 1221 s): raw/gate.txt.

## Limits
One rule (latest line per key); IDs grow without bound; generations accumulate; a stream restored under another name is another stream;
tree generations published outside transactions are no feed events (DF224), so a whole-store consumer sees only those of transactions.
