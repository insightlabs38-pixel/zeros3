# DF224: a supported change feed from committed native mutations, with cursors, snapshots and a backup that follows it

Contributor slot 1 of DF224-DF227. Pin research/next a2580d87 (engine ac32978f). Candidate 43c5eaa3: zeros3.go 4deb2cbb, zeros3_df224_test.go c3e851fe. MB = 10^6 bytes.

## What was built (zeros3.go section 16zs3; PROTOCOL "Change feeds", OPERATIONS "Following changes")
- `GET /_zeros3/v1/changes` (discovery `changes: 1`, owner route) and `zeros3 changes [read|status|snapshot|mirror]`. NDJSON: a head line, events, an end line with the next cursor.
- Events are read from committed records, never raw frames: bucket, bucket-config, bucket-delete, put (with the old identity it replaced), delete (with Kept), marker, forget, upload, abort, root.
  Each carries the commit's seq, its index inside the commit, `txn` for DF188 transaction rows and `end` on the commit's last event.
- **Newer paths are covered**: DF196 versions (version ids, delete markers, delete and promote by id), DF203 lifecycle passes (their deletes, prunes and aborts are ordinary events), DF204 root rows (`root`, tree or volume with generation and commitment).
- Cursor `zc1.`: store id, journal epoch, offset, seq, row index, CRC of the frame before. Refused: malformed (400), foreign store or copy ahead of this journal (410 ChangesForeign), folded away (410 ChangesExpired). Public identity is seq+index, not the offset.
- `snapshot=1` lists current state (and versions, uploads) under the commit lock with a cursor at that commit: the resync after an expired cursor. `wait=` long-polls (Journal.watch/wake).
- Scopes: bucket, prefix, owner (a bucket's incarnation by creation time, so a recreated bucket of another owner is not shown). Pages end at commits; one commit larger than the limit is split inside it and resumes from its own part (partFor/pageInside).
- `serve -changes-keep BYTES` keeps that much sealed history out of folds, so cursors last; default 0 keeps today's fold behaviour. `ChangesStatus` reports oldest/head/retained.
- `zeros3 changes mirror -dir`: a backup that applies pages, fetches content (If-Match for plain buckets, versionId for versioned), checks MD5/SHA-256, saves its cursor atomically and resyncs from a snapshot when its cursor expires.

## Results (raw/)
| | change feed | alternative |
|---|---|---|
| 40 real transitions of this repository (11,347 files, 205 MB) | 1 request, median 1,494 B, 0.52 ms; 130 KB in all | listing: 12 requests, 2.75 MB, 107.6 ms each, 111.3 MB; snapshot diff 2.9 MB, 57.8 ms, 116.0 MB |
| change sets | identical to listing diff and snapshot diff on all 40 | |
| acknowledged PUT to event (300 PUTs, long-poll) | p50 0.06 ms, p99 0.39, max 0.64 | |
| 100k-row transaction read in pages of 1000 | 1.05 s, page p50 3.6 ms, 45 MB read | rereading the transaction per page: 9.0-9.3 s, 678 MB |
| retained history, 60k overwrites (keep 0 / 1 MiB / 4 MiB) | from commit 43662 / 53665 / 20002 of 60001 | stored history 4.83 / 4.25 / 6.07 MB |
| PUT cost (4000 x 1 KiB, 8 workers, 6 interleaved rounds) | median 256.8 ms | pin 260.7 ms: no measurable difference |
Journal cost: only abort frames grew (bucket and key); 168 B per changed key were already written. Backpressure: the client pulls pages; the scan budget (64 MiB) bounds one request.

## Tests (raw/tests.txt, raw/race.txt; zeros3_df224_test.go)
Independent model consumer (TestDF224Model: 4 seeds x 260 steps of puts, versions, txns, multipart, delete/recreate, lifecycle, seal/fold, reopen; scoped consumer; expired -> resync) checks every old identity and leaves no gaps.
Also Lifecycle, Roots, Cursors (43 pages = 1 page, refusals, copy ahead), Wait, Concurrent, Mirror, Keep, FuzzDF224Cursor (45 s). Focused selection of 27 passed native and retired; race on TestDF224 passed.
**No validate.sh gate was run** (assignment). Labs: code/*.go.txt (tags df224lab, df224puts), code/s3sigv4.py for the CLI check (raw/cli.txt).

## Findings and limits
- History rows of a removed non-versioned bucket reappear in a recreated bucket of that name (store behaviour, not new); the feed and snapshot report them faithfully.
- Lifecycle events carry no origin; tree/volume generations published outside transactions are not events; J2 journals are refused; feeds read one node's journal.

## Handoff to DF227
Route and ownerOps entry, discovery field, `changes` command, `-changes-keep`, Journal.watch/wake, abort payload gained omitempty bucket/key (replay ignores them).
Not regenerated: source map lines, rgProducerSource/producer sums (TestDF45 producer tests will fail until regenerated), test cost tables (seconds above).
