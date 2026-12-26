# DF206: application transitions prepared durably, then decided by one transaction or given back

Contributor slot 3 to DF207, which integrates and runs the gates. Pin research/next ae0cc03a (DF200-DF203, engine 9cb43f34). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. DF150, 158, 163, 179, 182, 184, 186-188, 191, 203 and the current source were used; of OCI's descriptors the separation of content from what names it, of Iceberg's commit rules that a writer chooses what it validates (here: the names it changes, or the scope). Perf-book was not consulted.

## What was missing (cost map on the pin)
- **Nothing keeps a preparation.** What an online restore (DF191) has sent is garbage until a root names it; a hold in memory protects it, and stops all maintenance, until two minutes after the client. A restart forgets it.
- By hand: upload below another prefix, then `rename -replace` (DF188). Atomic, but it is not checked against the state it was made from, nobody knows that it is unfinished, it stays for ever, and giving it up leaves retained versions.
- `snapshot restore` refuses names that hold something else, `archive import` a scope that is not empty: neither replaces a release.
- Compared, not taken: a new kind of root for staged sets (every scan, mark, archive and repair would need to learn it); staged sets as snapshots alone (no S3 client could write one).

## What was built (zeros3.go 16zx3; OPERATIONS "Preparing a change before it is decided", PROTOCOL "Stages")
1. **`zeros3 stage`**, `/_zeros3/v1/stage`. Payload: ordinary objects in a bucket `stage-ID`, put by any S3 client, `put -mirror` (delta sync) or `import` out of archives. Expected heads: a snapshot of each scope. Typed roots: a fork of a tree or volume. Record: an object.
2. **Commit is one DF188 transaction** that moves the payload, deletes, and turns the record into "committed". So the state and the record cannot disagree, a repeated commit gets the first answer, and no content is touched. A tree or volume commits as the target's next generation.
3. **Refused, nothing changed:** a name (with a mirror: the scope) that is not what the base has; content other than what `check` verified (`-prepared`); no room in the budget of the names it is for (while staging).
4. **Reclaim:** `discard`, expiry after 7 days, and a sweep by the lifecycle runner that finishes what a crash cut off. All parts are in the usual lists.

**Objects and typed roots together, or two typed roots, can be staged and checked but not committed**: no record of the pin decides them at once. That is DF204's.

## Held out (code/HOLDOUT.md, fixed before the fetch; raw/heldout.jsonl; medians of 3; every key compared)
| | Django 5.1.3 to 5.2 | networkx 3.3 to 3.4.2 | botocore 1.35.50 to .90 |
|---|---|---|---|
| **looks that found a mixed release**: in place / hand / stage | **15 of 25** / 0 / 0 | 6 of 18 / 0 / 0 | 10 of 21 / 0 / 0 |
| ready to decide, ms: in place / hand / **stage** (with `check`) | 546 / 474 / **272** (339) | 171 / 140 / **149** (189) | 425 / 405 / **376** (434) |
| the decision, command included, ms: hand / stage | 58 / 43 | 45 / 37 | 39 / 43 |
| sent, MB: in place / stage | 7.5 / 7.5 | 4.1 / 4.1 | 13.2 / 13.2 |
| written, MB: in place / hand / stage | 16.1 / 17.1 / 9.5 | 5.5 / 5.7 / 5.2 | 17.7 / 18.3 / 16.7 |
| out of an archive, all, ms: import, restore, rename / stage | 675 / 706 | 260 / 320 | 643 / 725 |

`sync` in place publishes equal files again, `put` does not: that is the gain in time and writes for Django, not staging itself.
**Expectations.** Met: 1, 3, 4, 5. **Missed: 2**, for networkx the decision is 0.21 of the whole time in place (bound 0.2). **Missed: 6**, after gc and repack the stage's store is 2 to 12% smaller, not within 2%; part of it are the versions that `sync` made of
equal files, botocore's 3.5 MB are not explained. 5 says little: all chunks had arrived at the kill, 0 were sent again. One round on the final engine agrees (raw/confirm.jsonl); what changed after it is one check of the command line.

**Scale** (synthetic, raw/scale.txt), scope of 100,000 objects: 10 changes commit in 1.4-2.2 ms (80-92 before bases were read by name), 1000 in 11-12, 50,000 in 0.58-0.69 s, of which 0.44-0.51 until decided. `create` takes 82-121 ms: it builds the base.

## Proof
- **A model** from the documentation: 6 seeds of 220 steps, up to four stages against each other, writers and restarts beside them; in the lab 36 repetitions. It found names counted twice as conflicts. Its own mistake: a version that comes back is the same one.
- Copies of the store at every step of create, commit, discard, rebase and check: always before or after, the record right, the same request finishes, the sweep leaves nothing. Writers beside a commit: all that was acknowledged is committed.
- 40 rounds of SIGKILL of real servers, in a quarter with the pin's build serving and collecting between (raw/kill.txt); boto3 multipart into a stage; code/cli.sh. 28 planted defects are caught, five only after tests were added (raw/defects.txt).

## Limits
- About 500,000 objects a commit, other writers wait meanwhile. Buckets with S3 versions are refused, as by transactions. Not below an owner's path. Retained versions out of archives cannot be staged, only a snapshot's objects.
- Old and new content are both there until the next prune and collection. Staged copies count fully in budgets, also those kept by reference; a limit on retained bytes needs the staged bytes once more during the commit.
- `put` fetches the base's whole descriptor. One host, no power loss. Conflicts are by version: a client that writes the same bytes again is one.

## For DF204 and DF207
- **The staging contract:** `StageRecord` (scopes with bases, `StageRoot`{kind, target, generation, commitment, staged}); `stagePlan.apply(p, id, bases)` adds a stage's rows and conditions to any `transactionPlan`; `stagePublish` makes the next generation. **`stageDecidable` is the only place that refuses
  mixed stages**, `stageCommit` the only one that decides: a record over several kinds of roots goes there.
- `TransactionRequest.extra` runs under the commit lock after all changes and conditions; such a transaction may write to a bucket in `stages.shut`.
- Taken: section 16zx3, route `/_zeros3/v1/stage`, command `stage`, discovery `stage` 1, UUIDs of version 8 with `7a337374`. No format, feature or journal record. A stage marks the store `objecttxn`, as any transaction.
- Changed elsewhere: `budgetTable.of`, `ownFenced`, `commitTransaction`, `lifecycleRunner.loop`. The source map is regenerated; **producer source and sums are not** (TestDF45ProducerIdentity fails until then); costs of the 11 new tests are in raw/tests.txt.
