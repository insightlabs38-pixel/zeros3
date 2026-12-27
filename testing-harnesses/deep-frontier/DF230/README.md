# DF230: read-only bucket followers at the source's generations, with versions and settings

Contributor slot 3 of DF228-DF231. Pin research/next b6d507fd (engine e53ae50c). Candidate 5c8f3706: zeros3.go 9997238c, zeros3_df230_test.go fbb16ab3,
labs zeros3_df230_lab_test.go (tag df230lab), zeros3_df230_ab_test.go (tag df230ab, builds on the pin too). MB = 10^6 bytes.

## Selection (adaptive)
On the pin no second server can answer S3 reads of a bucket while the first writes it and say how new each answer is. DF181 replicas move capture
series (whole descriptors, current objects only, no versions or settings); DF183 moves a store once; DF205 views are cuts of one server; `replicate
-recursive` copies current objects under new version IDs; DF224 `changes mirror` writes a directory. Compared: generation routing over replicas
(mostly there: a view by commitment on a replica) and rejoin after a handoff (one-shot). Selected: followers, which also carry the supplementary item.

## What was built (zeros3.go section 16zl3; PROTOCOL "Followers", OPERATIONS "Followers")
- `/_zeros3/v1/follow` (discovery `follow` 1, not for owners) and `zeros3 follow run|status|check|get|stop`. A follower applies the source bucket's
  change feed commit by commit with the source's identities: manifest bytes (version IDs and manifest SHA-256), retained rows (ID, time, reason),
  markers, prune frames, versioning and lifecycle rules. Its frames are the source's frames. Uploads in progress are not followed.
- **Generation** = source journal seq through which every commit of the bucket is applied; `followers/BUCKET.json` holds store, cursor, generation,
  `applying` and `from` (the follower's own feed position) while commits are applied, `confirmed`, the last check. A transaction applies as one group.
- **Reads**: every answer carries `X-Zeros3-Follow-Generation`/`-Store`/`-Confirmed-Age`. `X-Zeros3-Min-Generation` waits or answers 503
  GenerationUnavailable; with the source's head it is a read index (latest-confirmed). `X-Zeros3-Max-Staleness` = stale but exact. Views of a
  followed bucket record `follow_generation` taken between commits, and with it are that generation or 503. `follow get` routes latest/min to the
  source when the follower lacks them; stale never leaves the follower; nothing older is served instead.
- **Catch-up and recovery**: pages are gathered until a commit ends; manifests come from the source (`?manifests`, only of versions it still has),
  chunks through the 16zj import. Folded cursors, pruned content and refused applies resync from the source's scope history at one commit
  (`?state`), dropping keys that went or parted. A crash while applying is resolved by reading the follower's own feed after `from`: what it shows
  is a beginning of the commits, the rest is applied once. A source moved by handoff (same store ID and journal) is followed on, no resync.
- **Fences**: S3 writes to the bucket 403; root commits, transactions, operator prunes 409 FollowerReadOnly; `lifecycles()` skips followers.
- **Supplementary (versioning and rules in state transfer)**: scope histories (15n2) taken live carry `versioning` and `lifecycle`; DF191's
  running-server import (`root/history`) and follower states apply them. Archive histories carry none and leave the bucket's settings alone.
- Shared code changed: runRootCommits (`replaces`; a row of no object = a marker as another store kept it), ChangeObject `manifest`,
  `archived_at`, `reason` (also in `snapshot=1` listings), scopeClosed, Transact's fence, ApplyHistoryPrune, viewFill, historyHead, scopeNow.

## Results (raw/)
| | follower | alternative |
|---|---|---|
| 40 real commits of this repository (1,402 files, 31.6 MB base; 244 MB of changed files as written) | per commit p50 7.9 ms, p90 18.4 ms; feed 0.11 MB, content 18.6 MB | resync per commit p50 36.6 ms; 34.1 MB |
| first state of that bucket | 152 ms, 31.9 MB on the wire | |
| acknowledged write to a read index read at the follower (400, writer at full speed) | p50 4.1 ms, p99 8.4 ms, max 38 ms | |
| plain 1 KiB GET, quiet (lab-readcost) | followed 12.7-14.6 us | source 13.2-14.6 us, own bucket 13.2-13.6 us |
| source down | 200/200 stale-bounded reads served, 200/200 latest refused | |
| 3,000 commits behind, cut mid-apply | reopen 9 ms, caught up 160 ms, 0 resyncs | new follower from state 183 ms |
| no followers: 4000 x 1 KiB PUT, 8 workers, 6 interleaved runs x 3 rounds | median 239.6 ms (208-357) | pin 237.3 ms (216-287): no difference |
Resync bytes grow with the bucket, feed bytes with the change; the content moved is the same (CDC chunks). LabReads' concurrent plain GETs (58 vs 32 us)
include the follower's applies beside them; quiet reads show no gate cost.

## Tests (raw/tests.txt; zeros3_df230_test.go)
Model (3 seeds x 160 random steps of every kind, folds, restarts), Reads, Interrupt (3 crash points), ReadIndex, Moved, Settings, FuzzDF230History
(120 s). 66 existing tests of the changed invariants PASS (82 s), retire-all and race lanes PASS, 38 rerun on the candidate. CLI with two `serve`
processes: raw/cli.txt. **No validate.sh gate was run** (assignment).

## Limits
- A whole bucket per follower, one source; a follower of a follower works by construction, untested. J2 journals (either side) have no feed.
- Plain reads are "at least G": a request that starts before an apply may see the newer state. Exact cuts are views. A view of a followed bucket
  holds the follower's applies while its instant is taken (a snapshot of the bucket).
- The source keeps nothing for a lagging follower: pruned content means a resync. `follow stop` promotes; reversing roles is a fresh follower.
- The settings still do not travel with archives, bundles, DF181 replica snapshots or owner detach/attach (DF234 for archives and bundles).

## Handoff to DF231
- Taken: section 16zl3 (after 16zl; DF228 has 16zl2), route `/_zeros3/v1/follow`, discovery `follow`, command `follow`, root dir `followers/`
  (handoffKnown; protect class local), headers X-Zeros3-Follow-*/Min-Generation/Max-Staleness/Generation-Wait, codes GenerationUnavailable (503),
  FollowConflict, FollowContentGone, FollowerReadOnly (409), ViewMember `follow_store`/`follow_generation`, rootCommitReq `replaces`. No store feature,
  record type or format change.
- Seam: the minimum generation is an input any authority can name: DF228's committed generation as `X-Zeros3-Min-Generation`, or `follow get -read
  min:N`. Owner scope (DF231): `follow` is refused below owners' paths (not in ownerOps, not announced).
- Regenerated here: source map (srcmap.py row). Not regenerated: producer source sums, test costs (raw/tests.txt has the times).
