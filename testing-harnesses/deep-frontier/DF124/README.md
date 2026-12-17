# DF124: sync client owns its requests after a fault
Baseline research/next fe1f3f01 (DF121_DF122_INTEGRATED). Even contributor; DF123 integrates, qualifies, publishes.

## Cost map (measured, raw/costmap-serve-*.txt; lab code/zeros3_df124lab_test.go.txt)
- CLI start is about 5 ms (init trace 1.5 ms). `serve` to "listening", first connect and first verified GET:
  15-25 ms on the held-out flask store, 60-85 ms on the synthetic store (7,950 keys, 40,000 puts); store open dominates.
- Idle SIGTERM exits in 1-3 ms (code 0). Under 8 writers and 4 large readers SIGTERM exits in 80-175 ms (code 0) with
  every acknowledged PUT exact. SIGKILL under the same load, then restart: first verified GET 17-73 ms, every
  acknowledged PUT exact, unacknowledged ones absent or exact (never wrong). A busy port fails at once with code 1
  after store open (15-70 ms). Base and candidate match (serve code is unchanged); no serve change is justified.
- The client is where faults cost: on the base binary one lost request made `zeros3 sync` fail or degrade
  (raw/faults-dev-final.txt, raw/dirfaults-heldout-final.txt). Lost discovery sent a full, unconditional PutObject to
  a ZeroS3 server. One reset, lost reply or 503 on a bulk upload, or a cut negotiate reply, failed a single-file
  sync. A stale keep-alive closed by a 2 ms idle proxy failed a run. In directory sync each turned a 36-request run
  into 4,500-34,000 requests (per-file fallback): 24.6 s instead of 1.8 s after one lost discovery.

## Change (zeros3.go, client only; no wire, format or server change)
- `peerReplaySafe`: a request is retried only when repeating it cannot change what the peer publishes: GET/HEAD,
  v1/v2 negotiate, v1 chunk PUT, bulk fetch and upload frames (the digest is the operation identity, the server
  verifies it before casWrite) and v3 describe/negotiate. HTTP method is not the test (an object PUT is excluded).
- `signAndDoLimit`/`signAndDoBody`: up to 3 attempts on transport error, cut reply, 429/500/502/503/504, full-jitter
  backoff (~100, 200 ms, context-aware); safe requests also carry a nil `Idempotency-Key` header (not sent, not
  signed) so net/http may replay them on a stale reused connection. Bulk negotiate and relay fetch retry a cut frame.
- Discovery with no HTTP answer returns `errPeerNoAnswer`; `syncFile` fails instead of falling back to PutObject
  (the fallback still follows any HTTP answer that is not compatible ZeroS3).
- Commits are never resent. A lost v1 commit reply runs `reconcileSyncCommit`: read the descriptor; applied only if
  it shows exactly the chunk list, type and metadata and the precondition (absent or expected ETag) no longer
  holds; else `errSyncCommitUnknown`. Directory windows already settle a lost batch commit (resolveDirSyncCommit).
- docs/ZEROS3_PROTOCOL.md: fallback follows an HTTP answer only; new "Client retries" section.

## Results (candidate = fixed build; raw/*-final.txt)
- Dev (requests store, 24 MiB fresh file, 2 rounds each): every single-fault case above ends exact with code 0 and
  no fallback; lost commit reply exits 0 (reconciled, one version). Bounded: 5 cut negotiates fail after 3 attempts;
  9 resets of discovery fail with nothing uploaded. Commit dropped before the server, or 503: exit 1, object absent,
  commit sent once ("outcome unknown" for the drop).
- Held-out (flask blob tree, 6,861 files, 101 MiB, into the synthetic store): every retried fault case exact on candidate
  in 36-39 requests, 1.8-2.2 s; base needs 4,597-34,269 requests and fails one file under 3x 503. Lost/reset v3 batch
  commit: same as base (existing per-file resolution). No-fault interleaved A/B, 6 pairs: median 1.92 s vs 2.01 s;
  A/A base vs base copy spread about 10% (raw/aa-heldout.txt). Single-file no-fault: 190-205 vs 205-232 ms.
- Client SIGKILL mid-upload (48 MiB, raw/clientkill.txt): destination absent (never partial), rerun exact and
  reuses the chunks already published (66%), base and candidate alike. The proxy's byte counter also counts the
  killed client's cut bodies, so use the rerun's reuse figure.

## Tests run (focused; normal and ZEROS3_G1_RETIRE_ALL=1 lanes, raw/tests/)
- zeros3_df124_test.go: classification table; one reset/lost/503/cut on discovery, bulk upload, bulk negotiate is
  retried, exact, bytes counted once, no retained version; retry bounded at 3; canceled backoff stops; no-answer
  discovery sends no object PUT; lost commit reply reconciles for a new key and for an ETag overwrite (one retained
  version); dropped or 503 commit sent once and not applied; directory window survives one describe/negotiate/upload
  fault with no per-file commit. Mutation: attempts=1 fails the retry tests, no reconcile fails the lost-commit test.
- `-run 'Sync|Bulk|Native|Replic|Restore|Snapshot|Repair|Probe|Projection|Fallback|Peer|Recover|DirSync|Batch|Transfer|Relay|DF124'`:
  ok normal (162 s); ok retire-all with the gate's authority skip (189 s). TestAuthority* fail in retire-all on the
  base too; they run natively and passed in the normal lane.
- Changed existing tests: TestDF86DirSyncSharedFailureFallsBackPerFile, TestDF86ReplicationWindowFailureFallsBack
  and TestBulkReplicate_InterruptedTransferResumesThroughNegotiation now fail the request on every replay, so they
  still reach the fallback and resume paths they test; one 500/503 alone is now absorbed by design.
- A first normal run hung in TestDF100RestoreCommitWitness: the retry loop waited for the transport to release the
  request body before reading an early answer. Fixed (no wait, as the base); the runs above are on the fix.

## Interface notes for DF123; thin spots
- Client-only: signAndDo stack, discovery, commitSyncObject, bulk negotiate/relay. A 503 on a replay-safe request
  is retried twice: server ingest admission answers are honored with backoff but not a Retry-After value.
- A 502/503/504 on a v1 commit is reported, not reconciled: a gateway timeout can hide an applied commit. Restore
  and witnessed or session commits, imports and namespace batch commits keep their own contracts (not reconciled).
- Not run: validate.sh final gates, -race, real network loss, slow links. `serve` logs "listening" before bind.
