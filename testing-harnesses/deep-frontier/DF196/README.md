# DF196: object versions for S3 clients, over the history the store has always kept

Contributor slot 1 to DF199, which integrates and runs the gates. Pin research/next 4493ff8d (DF192-DF195, engine e687561e). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. DF55, 100, 143-147, 177, 184, 186-188 and the current source were used; "Atlas" is in no branch; perf-book was not consulted.

## What was missing (cost map on the pin)
- **Retained, and out of reach.** Every overwrite and delete keeps the old state, but `versions` and `versionId` were refused: no S3 client could list, read, undelete or expire one. `zeros3 restore` and
  `versions prune` need the server stopped. A client that wants old states keeps a second key per version: twice the requests and CPU.
- **Ordinary clients failed on lists.** rclone, unless told the provider, asks with ListObjects V1 and got a 400, so `rclone sync` did not work. `StartAfter` was *ignored*: the whole list came back.
  boto3 got the metadata name `run-id` back as `Run-Id`.
- Compared and not taken: waiting reads for streams and one commit for appends to several (DF143's ideas; they save requests), checksums returned on GET. Neither makes something possible that was not.

## What was built (zeros3.go 16zs; contract: S3_COMPAT "Object versions")
1. **PutBucketVersioning (`Enabled`), ListObjectVersions, `versionId` on GET, HEAD, DELETE, copies and part copies, delete markers, x-amz-version-id on all writes.** Per bucket, on request.
2. **A version's ID is its manifest's UUID.** The object has it from its PUT, the retained row keeps it, and it stays when a delete makes an older version current again. So nothing records which rows are versions, and a row is 16 bytes shorter.
3. **A delete marker is a row of an empty object** with a manifest and type of its own. Folds, marks, checkpoints, archives and budgets needed no change, and there is no new record type.
4. **Deletes by version run online** in the commit group: a prune frame, and a PUT frame of the version below if that is current then. 1000 a request share one barrier.
5. ListObjects V1, `start-after` (also for file trees), metadata names in lower case.

## Held-out results (code/HOLDOUT.md, written before the fetch; raw/heldout.txt; medians of 3; every byte read compared with the files)
`versions` is this build, `keys` the pin with a client that copies each version to a key of its own; plain: no versions, new build against pin [pin against itself].

| | Django 5.1 to 5.1.8, versions / keys | date-fns 3.0 to 3.6 | plain, Django; date-fns |
|---|---|---|---|
| load, wall | **1.08 / 1.77 s** | **0.82 / 1.49 s** | 1.02 [0.99]; 1.00 [1.06] |
| load, server CPU | **1.37 / 2.26 s** | **1.02 / 1.84 s** | 1.02 [0.99]; 0.99 [1.04] |
| requests | 7211 / 14422 | 6244 / 12488 | same |
| written | 63.7 / 72.7 MB | 32.2 / 39.7 MB | 1.00; 1.00 |
| allocated after gc and repack | 13.1 / 14.6 MB | 4.9 / 5.8 MB | 0.99; 1.00 |
| old release read whole, p50 | 692 / 646 us | 538 / 525 us | - |
| list all versions | 82 / 65 ms | 77 / 54 ms | - |

- The Django set ran twice: in the first run the driver did not escape a file called `%2F.txt`, and the `keys` arm stopped. All numbers are of the second, on the final engine; nothing was tuned in between.
- Expected and met: wall, CPU, requests, settled size, plain within the spread. **Missed: written 0.88 and 0.81 (bound 0.75)**, since content is most of it, and **old reads of Django +7% per object (bound 5%)**; the lookup
  itself costs 1.5 us more in the server, the rest was not found. Lists of versions take 26 to 43% longer than those of the client's own keys.
- **Versions cost 3% CPU over none, and deletes more**: 4317 single deletes 407 instead of 357 ms, by thousands 51 instead of 28 ms, with 1.4 and 2.4 times the bytes, for the markers.
- Four unchanged clients (boto3, AWS CLI, minio-py, rclone; code/clients.py) pass, among them parallel ranges of an old version, `object_versions.delete()` and `rclone copy --s3-version-at`.
- **A key with 40,000 versions** is emptied in 0.47 s; the first form took 25 s, 1.5 s of it in one request under the namespace's lock. A page of its list takes 20 ms.

## Limits
- `Suspended`, MFA delete and lifecycle rules are refused. Old versions go by ID, `versions prune` or `-maintenance-keep-versions`, which counts markers as versions.
- Objects from before have an ID and not `null`; what was retained before is not shown to S3.
- **Transactions and `rename` (DF188) refuse to change such a bucket**: their rows have no room for IDs.
- The setting does not travel with scope archives, replicas or a detached owner; the IDs do, and show again once it is set there.
- Several appends published as one share a version; only the last returns its ID.
- Crash cases are SIGKILL and cut journals. Without publication units a crash between two frames leaves an unacknowledged delete half done; the same request completes it. One VM, no network delay.

## Proof
A model from S3's description over 1800 random requests in both publication modes, with appends, uploads, restores, prunes, seals, folds and reopens, each also compared with a replay of the original frames; 24 crash cases; writers and
readers beside collection; budgets against a full count. The model found a batch that lost sight of an object when its old version went. 29 of 29 planted defects are caught, four only after tests were added (raw/defects.txt). Runs: raw/tests.txt.

## For DF199
- Taken: section 16zs, store feature `objectversions`, `versioning` in the bucket's creation record (type 1, now repeatable), `Versions` in the checkpoint's bucket row, row type `application/x-zeros3-delete-marker`.
- **Whoever archives a root in a bucket with versions must name the row by `keepVersionID`** (`Store.archivedIn`), and a delete by a client must go through `submitRootCommits`. `rootCommitReq` items can now write several frames.
- To carry the setting across stores: read `bucketEntry.versions`, call `Store.KeepVersions` at the destination.
- Regenerate source map lines and `rgProducerSource` (TestDF45ProducerIdentity fails until then); srcmap.py has the row. Costs of the 8 new tests (6 s in all) are not in the registry. **No gate was run**, by assignment.
