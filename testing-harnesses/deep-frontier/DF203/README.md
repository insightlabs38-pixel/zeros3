# DF203: lifecycle rules, carried out by the store

Integrator of DF200-DF203 (integration and gates: last sections). Baseline research/next 6bd62120 (DF196-DF199, engine 70e64a20). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF55, 100, 143-147, 184, 186, 188, 191, 196 and the current source were used, and S3's documentation of the rules; perf-book was not consulted.

## What was missing (cost map on the pin)
- **"Nothing expires by itself"** (DF196). Every overwrite and delete is retained, since DF196 visible to S3 clients, and nothing ends it but a client that lists every version and deletes by ID, or two serve flags: one count of
  versions for all buckets, and the age of uploads below one prefix of one bucket. No rule by age, by bucket, for objects, or for delete markers. The S3 request for it was refused.
- Compared and not taken: a prefix as of a time (near DF201's restores), tar streams into trees (one more way in), `Suspended` versioning (needs "null" IDs). None of them lets a store run without a janitor.

## What was built (zeros3.go 16zs2; contract: S3_COMPAT "Lifecycle rules")
1. **Put, Get and DeleteBucketLifecycleConfiguration:** expiration by days or date, of noncurrent versions with `NewerNoncurrentVersions`, of delete markers, of unfinished uploads; by prefix and size. Tags, transitions and
   whatever the store does not know are refused: ignored, they would delete too much. `x-amz-expiration` and `x-amz-abort-date` in answers.
2. **`serve` carries them out**, without a flag, at S3's instants, the midnights UTC. Candidates are found without locks from the times in IDs and rows, and each is decided again under the commit lock: a write, new rules, a restore
   or a move of the bucket that comes between wins. Changes are ordinary frames, so a pass that is cut off is a shorter one.
3. **`zeros3 lifecycle plan`**: what rules would remove, now or at a later time, before they are set. S3 has no such thing. Also `status`, `run`, and `get`, `put`, `delete`, on a stopped store as well.
4. **Fixed on the way:** below an owner's path (DF184) `PUT /bucket?versioning` answered 200 and changed nothing.

## Held out (code/HOLDOUT.md, committed before the fetch; raw/heldout.jsonl; medians of three)
Stores with a real past: releases a week apart under a clock of their own, then served on today's. Rule: versions end after 30 days, two stay.

| | SQLAlchemy, 16 releases: rules / client on the pin | botocore, 10 releases |
|---|---|---|
| versions removed; left, in every round the same | 2986; 3400 | 91; 3580 |
| wall (final engine) | 20 (**47**) / 123-132 ms | 6 (9) / 52 ms |
| server CPU, in steps of 10 ms (final engine) | 10 (**20**) / 50 ms | 0 / 10 ms |
| requests | 1 / 10 | 1 / 5 |
| written | **0.19 / 0.94 MB** | 0.045 / 0.061 MB |
| store after gc and repack | 30.2 / 30.1 MB | 20.5 / 20.5 MB |

All expectations are met. After these runs a pass got its rests (next paragraph); raw/confirm.jsonl repeats them on the final engine.
The passes are too short there to say anything about others' latency, so (development, raw/many.txt): while **100 000 objects end** in 8 to 11 s, another client's p99 is 1.0 to 1.2 times what it is alone.
With commits of 256 instead of 64 it was up to 1.8 times. A pass that finds nothing reads a million rows in 0.55 s, without its rests (raw/scale.txt).

## Proof
- **A model from Amazon's text, over simulated months:** two buckets live for 90 days under random rules that change, with overwrites, deletes, undeletes, uploads, checkpoints and restarts, in a bubble with its own clock where the
  server acts by itself. 40 seeds, 7600 comparisons of every version (4 seeds stay in the tests). It found a wrong assumption: an undeleted version is new to the bucket and old to the rules.
- Passes cut after every commit, writes and new rules between choice and commit, writers beside passes and collection, receipts, budgets, owners: 8 tests, 6 s. 37 planted defects are caught, five only after the tests were made stronger (raw/defects.txt).
- boto3, AWS CLI, minio-py and s3cmd set, read and delete rules unchanged, and what they cover goes (code/clients.py). The pin refuses a marked store.

## Limits
- An expired object in a bucket without versions is retained like a deleted one; `NoncurrentVersionExpiration` ends that, too, which S3 has no need for.
- A replaced delete marker is as old as the oldest version left above it, so it can stay longer than in S3.
- The rules do not travel with archives, bundles or replicas. Ages trust the host's clock. One host, one virtual disk, cuts at commits, no power loss.
