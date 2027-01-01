# ZeroS3 operations

This guide covers routine operation, backup, recovery, upgrades, maintenance,
and incident handling for a single-node ZeroS3 store. The underlying storage
model is described in [ARCHITECTURE.md](./ARCHITECTURE.md), while
[../STATUS.md](../STATUS.md) defines the current deployment limits and format
policy.

## Deployment model

A ZeroS3 store is currently:

- single-node;
- owned by one serving process for normal writes;
- protected by a filesystem lock against conflicting exclusive maintenance;
- recoverable through immutable content, manifests, journal state, snapshots,
  and portable bundles.

There is no distributed failover or multi-writer consensus.

## Before using real data

Use credentials that are not the public README examples:

```sh
export AWS_ACCESS_KEY_ID='replace-me'
export AWS_SECRET_ACCESS_KEY='replace-me-with-a-long-secret'
export AWS_REGION='us-east-1'
```

ZeroS3 currently supports one static SigV4 identity. It does not provide IAM,
STS, ACLs, or a policy engine.

Use TLS when traffic can cross an untrusted network. ZeroS3 can terminate TLS
with Go's HTTP/TLS server, but it does not automate certificate issuance or
renewal.

Choose a persistent store path whose filesystem, backup, and failure behavior
you understand. Warm and cold tier roots may live on separate mounts, but all
configured roots remain part of one logical store.

## Starting and stopping

Start a store:

```sh
./zeros3 serve -store /srv/zeros3
```

The default listen address is loopback. Configure non-loopback serving only
after setting real credentials and, where appropriate, TLS.

For normal shutdown, send SIGINT or SIGTERM and let the graceful drain finish.
Abrupt termination is tested on selected paths, but it is not the recommended
administrative stop procedure.

Startup loads the namespace from `journal/namespace-v4.zck` when that derived
checkpoint verifies against the journal (file digest, page structure and the
journal prefix it covers) and replays only the journal after it; with no
checkpoint it replays the whole journal. A checkpoint that is present but
damaged, written for another store or contradicted by the journal is refused,
not skipped (see "Journal damage" below). The server publishes a fresh checkpoint in the
background when it starts with a replayed suffix of 16,384 rows or more and
whenever the in-memory overlay grows past its consolidation limit; publication
is crash-safe (sync, rename, directory sync) and shutdown abandons one in
progress. `serve -namespace-checkpoint=false` or
`ZEROS3_NAMESPACE_CHECKPOINT=off` (any command) replays the whole journal and
never publishes. `zeros3 namespace-checkpoint -store DIR` publishes one offline;
its `-compact-history` flag is deprecated and has no effect.

## Journal history

Online maintenance and `gc -apply` compact the journal once 1 MiB of it is durable
and unsealed: it is compressed into `journal/history/`, and ranges of which a third
or more is superseded are folded into their net effect (see ARCHITECTURE.md). The
folded history stays below about 1.5 times what the store retains, which includes the
receipts of [operations](./ZEROS3_PROTOCOL.md#operation-receipts) that appends replaced:
their frames stay for 24 hours and 15 minutes. A fold needs free
space for the run it writes, at most the size of what it replaces, until the old
files go; they stay while a shared opener holds the store.

- A folded store carries the feature `journalfold`, set just before its first fold,
  and builds before DF144 refuse it. Stores created by this build fold by default;
  create one with `ZEROS3_JOURNAL_FOLD=off` to keep older builds able to open it.
- An existing store keeps every frame until you ask: `zeros3 journal seal -fold`
  (offline; add `-upgrade` if it was never sealed) folds it now and from then on.
- `zeros3 journal unseal` (offline) goes back. Before any fold it restores the exact
  original log. After one it writes a new plain log with the same objects, versions
  and open uploads, numbered from 1, and keeps the folded original in
  `journal/quarantine/`. If it is interrupted the store refuses to open until the
  command is run again.
- The folded frames are gone from the live store. An incremental reader whose saved
  journal position lies inside a run gets an explicit error and must start over from
  the current namespace. To audit every commit, keep backups or leave folding off.
- `journal salvage` cannot cut inside sealed history of a folded store; unseal first.

## Journal damage

The journal's v1 frames carry no commit boundary, so the frames alone cannot
tell a write that never reached its fsync from a damaged acknowledged frame.
The ack watermark, `journal/visibility.ack`, supplies that boundary: after each
group's fsync, and before the group is acknowledged, the owner records the
journal's acknowledged end there (two 512-byte slots, the newer valid one
counts). An owner open then decides:

- **Damage past the watermark, in the boot that wrote it** (the process
  crashed, was killed or ran out of memory, the host kept running), when the
  tail has the shape an interrupted write leaves: the bytes past the valid
  prefix were never acknowledged, so the open moves them to
  `journal/quarantine/tail-*/` (`tail.bin` and a `record.json` with the offset,
  SHA-256, damage and proof), cuts the journal there, logs `recovered
  automatically` and opens.
- **Damage past the watermark after a host restart:** recovered the same way
  in sync mode (below); in the default lazy mode the newest slot may not have
  reached the disk, so the open refuses as before.
- **Damage at or below the watermark, or a journal shorter than it,** a
  frame-boundary cut included: acknowledged history is damaged, so the open
  refuses with cause `watermark-below`. Only `journal salvage` cuts it.
- **Other damage past the watermark in the same boot** (not a torn shape) is
  refused as an anomaly, and so is anything when the watermark is missing,
  unreadable, written for another store or switched off.

A refused open names the offset, frame sequence and cause, and changes
nothing. `ZEROS3_JOURNAL_WATERMARK` selects the mode for every command:

| Mode | What it does | Cost per group commit |
|---|---|---|
| `lazy` (default) | slot written after the fsync, synced on open and close | one 512-byte pwrite, no extra fsync |
| `sync` | slot also fsynced before the acknowledgement; recovery also after a host restart | one extra fsync |
| `off` | no watermark; the file is removed, every damaged tail refuses (FB-01 behaviour) | none |

Older builds ignore the file. After one of them has written to the store the
watermark lags behind the journal until this build opens it again, and damage
in the frames the older build added would be taken for an interrupted write
in that window: let this build open the store before relying on it.

```sh
./zeros3 journal inspect -store /srv/zeros3          # add -json for a report
./zeros3 journal salvage -store /srv/zeros3 -cut OFFSET -i-understand-data-loss
```

`inspect` reports the earliest invalid offset and cause, whether valid frames
follow, whether a corrected length checks out, each checkpoint's status, the
watermark (offset, mode, whether it was written in this boot) and whether an
owner open would recover the tail automatically, and a classification with its
confidence. It exits 1 when the journal is damaged and an open would not
recover it, or when it proposes a salvage. `salvage` needs the store offline
and a frame-boundary cut at or below the valid prefix. It copies the original
journal into `journal/quarantine/salvage-*/`, verified by SHA-256, writes a
`record.json` of the cut and hashes there, moves the watermark and any
checkpoint it no longer trusts beside them, and only then replaces the live
journal; the next owner open writes a fresh watermark. Frames past the cut leave the live store whether or not they
were acknowledged; a cut at the end of the journal keeps every frame and only
moves an unusable checkpoint aside, so the next start rebuilds it.

Read-only commands never write the journal. Over a damaged tail, `verify`,
`repair`, `export` and `namespace-checkpoint` refuse, because they would report
on or publish a namespace that may be missing acknowledged mutations;
`stats`, `versions`, `tier status` and `doctor` serve the valid prefix and
print a `WARNING` that their report covers only that prefix.

## Health checks

Use the lightweight structural check for routine validation:

```sh
./zeros3 verify -store /srv/zeros3
```

Use deep verification when you need to rehash live content:

```sh
./zeros3 verify -store /srv/zeros3 -deep
```

Typical reasons to run a deep check include:

- suspected corruption;
- storage-device trouble;
- validating a restored store;
- checking important data before destructive maintenance.

For lifecycle/integrity diagnostics:

```sh
./zeros3 doctor -store /srv/zeros3
```

For storage accounting:

```sh
./zeros3 stats -store /srv/zeros3
```

Machine-readable JSON forms are available where documented by the CLI.

### What each owner takes

`stats -bucket` compares current objects with each other, before compression. For "who uses this disk", with versions, snapshots, volumes and file
trees, use:

```sh
./zeros3 usage -store /srv/zeros3                      # every bucket (with its snapshots), volume and tree is an owner
./zeros3 usage -store /srv/zeros3 -owners teams.json   # or named ones
```

```json
{"owners": {"web": ["bucket:site", "bucket:shared/web/"], "data": ["volume:UUID", "tree:UUID"], "rest": ["*"]}}
```

A prefix ends where it is written (`shared/web/` is not `shared/website`), the longest one decides, a snapshot goes with its bucket and its rows by key, and what no
rule names is its own owner. Without `-owners`, the owners recorded in the store (`zeros3 owner`) are reported as `owner:NAME`, a root without one by itself; `usage -owner owner:NAME` is one of them.

| column | meaning | sums over owners |
|---|---|---|
| logical | apparent size of the versions and generations the roots name, each once | nothing in particular |
| referenced | all records the roots reach, shared or not | counts shared records again |
| exclusive | records nobody else reaches: they go, after `gc` and `repack`, if all of the owner's roots go | leaves shared records out |
| and coding | their part of the references and dictionaries that packs keep to decode them. Other records use these too, so only some of it goes | the same |
| charged | every record, with its coding, divided equally among the owners that reach it | exactly the store's records |

Charging is a convention, not a measurement; `-shared separate` charges only exclusive records and shows the shared ones on a line of their own. Deleting *one* owner
raises the charges of those who shared with it. `repack` also codes what remains anew, so the space gained can differ from exclusive in either direction: on
twenty owners of four real stores by up to 9% of the store's records, mostly by less than 2.5%. "For retention" is the part of the charge that only older versions, snapshots and older generations need.

Bytes are allocated bytes of the store's directory. Offloaded packs (their recorded length, not a provider's bill) and parity are columns of their own and are not to be
added to them. Below the table every other allocated byte has one line (journal, indexes, framing of packs, dead records), so the table and the lines add up to what
`du` finds. The JSON form has all amounts by reason: `current`, `retained`, `pending` (open uploads).

The command reads the store like `stats`, costs about the same, may run beside a server and writes nothing. If it finds damage it says INCOMPLETE and exits with 1.
Nothing decides by its numbers: `gc` and `repack` look for themselves.

To pass numbers on to an owner, `-owner NAME` prints that owner alone, and only amounts that do not depend on others. `-charges` adds exclusive and charged; from
these an owner can tell whether somebody else stores the same content.

## Online and offline operations

The practical rule is:

> Stop `zeros3 serve` before any command that requires exclusive store
> ownership.

The live server holds a shared store lock. Destructive physical maintenance
requires the exclusive lock and should fail rather than race normal writes.

One process has a store open for writing. A second `serve`, or `restore` beside
a server, is refused at open; before DF142 both could acknowledge writes and
damage the journal. A replacement server therefore starts only after the old
one has exited. The lock is a local `flock`: it does not reach builds before
DF142, nor another host on a shared file system.

Common online operations include S3 reads/writes, snapshots, sync, replication,
repair, and read-only inspection.

Common offline/exclusive operations include imports with `-store` (with `-endpoint`
a running server takes them: "Into a running server" below), compact, destructive GC, repack, tier initialization/movement/rebalance, and history pruning. A
server started with `-maintenance` performs GC, repacking and keep-last history
pruning itself while it serves (see "Online maintenance" below).

## Backup

### Full portable backup

A portable backup starts with an immutable snapshot and exports it as a
self-contained `.zs3b` bundle.

1. Create a snapshot.
2. Export it to a full bundle.
3. Verify the bundle.
4. Copy the bundle to independent storage.
5. Periodically test restoration into a fresh store.

Create and list snapshots:

```sh
./zeros3 snapshot create   -endpoint http://127.0.0.1:9000   s3://important-bucket

./zeros3 snapshot list   -endpoint http://127.0.0.1:9000
```

In a store created by this version a snapshot of 32 or more objects shares what did not change with those before it, so
frequent snapshots of a large bucket cost what changed (docs/ARCHITECTURE.md, "Scope catalogs"). The first such snapshot makes builds before
DF182 refuse the store. `ZEROS3_SNAPSHOT_CATALOGS=off` when the store is created, or at any later start, keeps the older form for new snapshots;
`on` starts catalogs in an older store. A store that has the marker keeps it: to go back to an older build, export bundles and import them there.
Nothing shares with a deleted snapshot: keep the newest one of a bucket until the next is taken.

Export a full bundle:

```sh
./zeros3 bundle export   -store /srv/zeros3   -snapshot SNAPSHOT_ID   -out backup.zs3b
```

Verify it:

```sh
./zeros3 bundle inspect -in backup.zs3b -verify
```

A full bundle contains the snapshot descriptor, all referenced manifests, and
all unique logical chunk payloads required by the snapshot.

With `-endpoint` instead of `-store`, a running server streams the bundle, so
the store stays in service:

```sh
./zeros3 bundle export -endpoint http://127.0.0.1:9000 -snapshot SNAPSHOT_ID -out backup.zs3b
```

The snapshot cannot be deleted while it is exported (409 `SnapshotBusy`);
writes and online maintenance go on. The file appears only when it is complete
and its SHA-256 matches.

### Incremental bundle chains

A `.zs3d` delta contains complete target metadata but omits payload already
available from one exact base snapshot.

```sh
./zeros3 bundle export   -store /srv/zeros3   -snapshot TARGET_ID   -base-snapshot BASE_ID   -out update.zs3d
```

Verify a delta against its base store:

```sh
./zeros3 bundle inspect   -in update.zs3d   -verify   -base-store /srv/zeros3
```

A delta is not self-contained. Keep periodic full bundles instead of depending
on an indefinitely long chain of deltas.

A practical pattern is:

```text
full S0
  -> delta S0->S1
  -> delta S1->S2
  -> new full checkpoint
```

## Restore

Import a full bundle into a fresh or compatible destination store. For a new
destination name a directory that is not yet a store: the import then creates
it at the packed format level and writes packs instead of a file per chunk,
about half the disk space and writes for compressible content:

```sh
./zeros3 bundle import   -store /srv/zeros3-restored   -in backup.zs3b
```

Bundle import publishes the snapshot descriptor last. An interrupted import may
leave unreachable chunks or manifests, but it must not expose an incomplete
snapshot.

After import, start the destination server and restore the snapshot into an
explicit live bucket/prefix.

For a delta chain, import the exact base first, then apply deltas in order:

```text
full S0
delta S0->S1
delta S1->S2
```

A delta cannot repair a damaged base-referenced chunk because it intentionally
contains no payload for that chunk. Repair or restore the base before retrying.

### Archives: many roots in one file

For keeping rather than moving, `zeros3 archive` writes any number of snapshots,
volume generations and file tree generations into one tar file, each piece of
content once. It opens with ordinary tools for as long as those exist: the first
member explains the format, the second is a reader that needs only Python.

```bash
./zeros3 archive create -store /srv/zeros3 -all -out 2027-01.tar          # every snapshot and generation
./zeros3 archive create -endpoint http://127.0.0.1:9000 -snapshot ID -volume ID@all -out part.tar
./zeros3 archive verify 2027-01.tar                                       # every byte, and that nothing is missing
./zeros3 archive list 2027-01.tar
./zeros3 archive cat -snapshot ID -key etc/app.conf 2027-01.tar
./zeros3 archive extract -tree ID -gen 3 -out ./tree 2027-01.tar
./zeros3 archive import -store /srv/zeros3-restored 2027-01.tar           # IDs, manifests and commitments unchanged
```

- **Not in it:** what buckets hold now and their versions, unless named by `-scope`
  (below, with the bucket's versioning and lifecycle rules); multipart uploads, the journal, other settings. `-all` takes existing snapshots.
- **Smaller next time:** `-base 2027-01.tar` leaves out what that archive holds.
  The new file then needs it, and everything it was itself based on, for ever;
  `archive inspect` lists the IDs. Nothing opens while one is missing. Losing a
  base loses every archive on it, so write a full one now and then.
- **A part, or a merge:** `archive create -from FILE [-from FILE] ROOT...` works
  on archives and bundles without a store. With all bases given and no `-base`,
  the result stands alone.
- **Compression:** LZMA (`.lzma` members) by default, 1 to 5 MB of
  content per second and core. `-compression gzip` takes a tenth of the CPU or less
  and gives files 1.7 to 3.2 times as large where versions resemble each other.
- **Cores of a running server (DF240):** an export with `-endpoint` (archives, `capture archive`, `workspace export`, `patch create`) codes on one
  core and on those the server lends it, one block at a time: all but one of its cores (GOMAXPROCS, which follows a container's CPU quota), while no S3
  request has begun within 100 ms and the Go scheduler shows no waiting, and while the live heap and the loans stay below half of its memory budget
  (the least of GOMEMLIMIT, the cgroup's limit and the host's memory; about 96 MB a loan for LZMA). The file is the same, byte for byte. While S3 clients
  are served an export goes on at one core. Discovery's `host` says the budget and how many loans were made and declined.
- **Damage:** a damaged block costs what lies in it, up to 4 MiB of content; reads
  of it fail and all others still work. There is no redundancy inside. Keep a recovery file (below) or two
  copies: `archive repair -out NEW FILE COPY` writes the archive again, byte for
  byte, as long as no part is damaged in both. An import publishes nothing from an archive it cannot read in full.
- **Memory and space:** writing takes 200 to 650 MB of memory with four cores and
  no space but the output; an import checks for free space first.

### Recovery files and pieces

```bash
./zeros3 archive protect 2027-01.tar                                  # writes 2027-01.tar.zps, a seventh of its size
./zeros3 archive verify 2027-01.tar 2027-01.tar.zps
./zeros3 archive repair -out good.tar 2027-01.tar 2027-01.tar.zps     # byte for byte, or nothing
./zeros3 archive protect -k 4 -m 2 -to /disk1 -to /disk2 -to /disk3 -to /disk4 -to /disk5 -to /disk6 2027-01.tar
./zeros3 archive repair -out good.tar /disk[1-6]/2027-01.tar.*.zps    # any four of the six
```

- A **recovery file** undoes damage to a file that is still there: one run of up to an eighth of it, a cut end, or scattered sectors as long as no
  more than two of the 16 slices of a row are hit. In a file of 3 MB that was 10 bad sectors in every one of 20 trials, and 40 in
  2 of 20; with `-m 4` (a quarter of the size) 19 of 20. The file itself is not changed. Keep the recovery file elsewhere if you can.
- **Pieces** (`-to`, once per directory) replace the file: any K of the K+M are enough, and none is a whole copy. That the directories
  fail one by one is your statement.
- It works for any file, bundles included. An archive is verified first and not protected if it is damaged.
- `repair` takes damaged copies, recovery files and pieces together, in any order.
- `zs3recover.py`, written beside the first file, does the same with Python's standard library and says what the format is.

### Media sets: an archive on offline media

For disks or cartridges kept apart, `archive media` writes an archive as K+M media, one per directory. Any K are the archive, and
each one alone lists it and plans any root, so a restore needs only the media that hold what it wants:

```bash
./zeros3 archive media -k 4 -m 2 -to /mnt/c1 -to /mnt/c2 -to /mnt/c3 -to /mnt/c4 -to /mnt/c5 -to /mnt/c6 -label 2027-01 2027-01.tar
./zeros3 archive list /mnt/c5/2027-01.m04.tar                         # one medium: every root, and medium.json says which media hold each
./zeros3 archive cat -snapshot ID -key etc/app.conf /mnt/c1/*.tar     # works if the content is on the media given, else names those that would do
./zeros3 archive recall -plan -volume ID@3 /mnt/c1/*.tar              # what each medium gives, and a model of the time (tape, disk or MOUNT,SEEK,MBPS)
./zeros3 archive recall -job ./r1 -volume ID@3 /mnt/c2/*.tar          # stages what that medium holds of it; again for each medium as it comes back
./zeros3 archive recall -job ./r1 -lost 1 /mnt/c5/*.tar /mnt/c6/*.tar # medium 1 will not come: its part is rebuilt from the others
./zeros3 archive import -store /srv/restored ./r1                      # the job, once complete, is read instead of the media
./zeros3 archive repair -out 2027-01.tar /mnt/c[1-4]/*.tar            # the archive file again, byte for byte
```

- A medium is a tar: medium.json, the archive's bytes outside its content blocks (about 1% of an archive), the recovery piece of
  `archive protect -to` unchanged, and the digest of every slice. Older builds and Python repair from the pieces taken out with tar.
- Every slice staged or decoded is proven before it counts; a recall that breaks off is run again. The job holds only what the roots need.
- Space: (K+M)/K of the archive, and on each medium its metadata and slice digests (at most 1.5 MiB). The model is a model, not a measurement.

### Recovery plans: what a restore must bring back (DF235)

An archive brings content back, but not everything that makes a store behave as it did: whether S3 clients see a bucket's
versions, its lifecycle rules, an owner's attachment (a new store has another ID), the tier policy and protection. A plan is one
small file of the store's roots (every snapshot, every generation of volumes and trees, every bucket's history, each with its
commitment), its settings, and which of the copies given hold which root. Keep it with the copies.

```bash
./zeros3 archive create -endpoint "$URL" -scope s3://code -tree "$TREE@all" -out code.tar   # the copies first
./zeros3 recovery plan -store /srv/zeros3 -out code.plan code.tar   # also while the store is served; domains from PROTECT.json
./zeros3 archive protect code.plan                                  # a plan is a file like any other
./zeros3 recovery run -plan code.plan -store /srv/new code.tar       # or -domain DIR ... of the lost store's domains
./zeros3 recovery check -plan code.plan -store /srv/new             # exit 1 if anything differs
./zeros3 recovery discard -store /srv/new                           # what a run that stopped left in /srv/new.recovering
```

- **Before:** `uncovered` lists roots that no copy holds, `from_the_plan` the settings that only the plan holds.
- **run** imports into `NEW.recovering/store`, sets what the copies did not bring, attaches owners whose buckets are all back with
  their creation instants, checks, and only then renames the store to NEW. A value a copy brought that differs from the plan's
  is reported, never chosen. Protection comes back beside the store; for domains give `-protect-domain`, or accept an unprotected
  store with `-unprotected`. A rerun of the same plan goes on; another plan's staging directory is refused.
- **check** names missing roots, roots at another commitment, settings that differ, and roots the plan does not know (`extra`:
  newer, or a generation that the restore itself wrote, such as an owner's record).
- **Limits:** a plan of a serving store is exact per root, not one instant. It does not carry budgets (a file of `serve`),
  followers, pools or replicas, which are of a server, not of a store. Open uploads are counted and lost, as in any archive.

### One owner's bucket or prefix, with its versions

A scope is a bucket or a prefix of it. Its archive holds the objects, every retained
version with its ID, time and reason, and the snapshots taken inside the scope, all
of one instant, and nothing of its neighbours.

```bash
./zeros3 archive create -endpoint "$URL" -scope s3://apps/team-a -plan       # inventory: versions, objects, content, digest
./zeros3 archive create -endpoint "$URL" -scope s3://apps/team-a -out a1.tar # or -store DIR of a stopped store
./zeros3 archive verify a1.tar
./zeros3 archive import -store /srv/team-a a1.tar                            # "exact": true
./zeros3 archive list -versions a1.tar
./zeros3 archive cat -key team-a/report -version VERSION_ID a1.tar
```

- **Settings:** the archive of a whole bucket also carries its versioning and lifecycle rules, and an import, offline or into a running
  server, gives them to the bucket. One with either set needs the feature `settings`: builds before DF234 refuse it rather than
  import a bucket that would behave otherwise. An owner's checkpoint keeps them too, and attach gives them back.
- **Is it all there?** `state_sha256` is a digest of the scope's objects and versions.
  Two stores that give the same with `-plan` hold the same. An import compares it itself.
- **Moving an owner** with a short stop: archive and import while clients go on, then
  stop them, write a second archive with `-base a1.tar` (needs `-store`, so the source stopped) or
  a whole one from the running server, and import that. Only what is new is added.
- **An import refuses** a scope in which the store has anything that the archive does not
  continue: other keys, other versions, an upload in progress, or a source that pruned all the versions
  since. Nothing is written then. An interrupted import is run again. Keys beside the scope do not matter.
- **Left out**, and listed under `left_out`: multipart uploads in progress and snapshots of
  more than the scope. Volumes and trees belong to no bucket; name them with `-volume` and `-tree`.
- Nothing is removed at the source: delete the objects, then
  `versions prune -prefix`, `gc -apply` and `repack -apply`, once the copy is proven.
- While a server writes the archive of a scope, or plans it, maintenance passes wait. A slow
  receiver delays them.
- An archive is not an access boundary: whoever has the server's one credential can archive any scope.

### Into a running server

`archive import`, `bundle import` and `owner restore` also take `-endpoint` instead of `-store`. Then nobody has to wait for one
bucket, volume or project that comes back:

```bash
./zeros3 archive import -endpoint "$URL" -scope s3://apps/team-a a2.tar a1.tar     # or everything in the files
./zeros3 bundle import  -endpoint "$URL" full.zs3b update.zs3d                    # snapshots, volumes, trees; a delta with its bases
./zeros3 owner restore  -endpoint "$URL" -rename shop-docs=docs shop.tar
```

- **The result is that of an import with the server stopped**: the same IDs, versions, times and commitments, `"exact": true` for a scope,
  and the same refusals. The client needs the files and the address, nothing else; the server needs no space but for the content.
- **Only what the server lacks is sent.** A bucket that was deleted by mistake and not yet collected comes back without its content being sent. A
  restore that broke off, also by a restart of the server, is run again and goes on.
- **Order:** content first, then snapshots, volumes and trees, one by one, then scopes. While a scope is committed, writes to its
  keys get `503 SlowDown`: seconds for a hundred thousand keys. Everything else is served all the time.
- **Readers** see each key of the scope appear with its last state and all its older versions at once, never an older version as the current one. The keys
  do not appear all at the same moment.
- **Budgets** are asked before the first key is committed. What does not fit is refused whole, with `QuotaExceeded`. By unique bytes, content that versions share counts once.
- **Maintenance passes wait** while a restore runs, and up to two minutes longer if its client died. A keep-last rule applies to restored versions as
  to all others, at the next pass.
- A client on a slow link gives its rate: `-wire-link-mbit 100` compresses what it sends. On a fast one that only costs CPU:
  `repack` and online maintenance code either form to about the same size.
- Client and server each need about 3 KB of memory per version and object of the largest scope. An older server is refused before anything is sent.

### Files straight from bundles

To get files back, no store is needed. `list`, `cat` and `extract` read bundle
files in place: bundles of snapshots, volumes and file trees with their deltas,
in any order.

```sh
./zeros3 bundle list backup.zs3b update.zs3d
./zeros3 bundle cat -key etc/app.conf update.zs3d backup.zs3b
./zeros3 bundle extract -out ./restored backup.zs3b update.zs3d     # the snapshot of the last file named
./zeros3 bundle extract -tar - backup.zs3b | ssh host tar -xf - -C /srv
./zeros3 bundle extract -out disk.raw volume.zs3v                   # a sparse image
./zeros3 bundle extract -owners -out ./tree tree.zs3t tree-2.zs3t   # links, modes, owners, times
```

`extract` checks the SHA-256 of every file named, then every chunk and every
object. The destination must not exist and appears only when it is complete and
durable; the space needed is that of the result. `list` and `cat` do not read
payloads they do not need, so they find damage only in what they return.

### Snapshots as files

`snapshot export` writes a snapshot of an offline store (`-store`) or of a
running server (`-endpoint`) as a directory (`-out`) or a tar stream (`-tar`).
`bundle extract` takes the same options.

- Keys are not paths. A key that cannot be a file (`a//b`, `../x`, `a` next to
  `a/b`, a component over 255 bytes) refuses the whole export; with `-catalog`
  its bytes go to `.zeros3/objects/N` instead. `-portable` also treats names
  that Windows cannot store or that differ only in case that way. Names that
  differ only in Unicode normalization are not detected; a target that joins
  them fails the export.
- `.zeros3/catalog.json` lists every key exactly, with where its bytes are, its
  SHA-256, ETag, content type and metadata. User metadata such as an `mtime`
  header stays there and is never applied to the file. Modification times are
  the objects' creation times.
- Long runs of zeros become holes. An object does not record holes, so this
  saves space and says nothing about the original file.
- A tar has no checksums. When `snapshot export -endpoint -out` unpacks one, it
  checks every file against the catalog; other tar programs do not.
- A directory or a tar is for reading elsewhere. To bring a bucket back with
  its metadata and ETags, keep a bundle.

## Filesystem-level backups

A stopped store can also be protected by a filesystem snapshot or copy.

If you use this method, treat all configured roots as one store. Do not copy
only `store/packs/` while omitting journal state, manifests, snapshots, loose
chunks, tier roots, `FORMAT.json`, or tier metadata.

Portable `.zs3b` bundles remain the simpler logical backup format when moving
data between machines.

A store with a remote tier (`remote init`, offloaded packs) is **not**
self-contained: its offloaded pack bodies live only in the bucket, and a
filesystem copy shares the original's store identity and bucket prefix. Once
the original prunes, collects garbage and runs `remote collect`, it deletes
remote bodies the copy still needs. **A filesystem copy of such a store is not
protected and is not a backup.** Bucket versioning does not make it one: the
copy reads objects by key, and a collected key answers "missing" whatever
older versions the bucket keeps. Use a managed remote backup (below) or
`bundle export` (which reads offloaded bodies).

### Managed remote backups

`remote manage -init` makes the store the owner of a managed repository: an
immutable root manifest per backup and a registry under `meta/` in the same
bucket prefix, written only by the owner with conditional requests (the
endpoint must support `If-Match`/`If-None-Match`; `-init` probes it). Only
a managed owner collects; on an unmanaged store `remote collect` and online
maintenance refuse to delete anything (offload still works). `-init` on a
store that has already offloaded holds collection: adopt each earlier
unmanaged copy with `remote backup create -from COPY`, then lift the hold with
`remote manage -release-hold -confirm-no-unmanaged-copies -apply`. Pass
`-confirm-no-unmanaged-copies` to `-init` only when no such copy exists.

```bash
./zeros3 remote manage -store /srv/zeros3 -init -apply
./zeros3 remote backup create -store /srv/zeros3 -dest /backups/zeros3-1
./zeros3 remote backup verify -artifact /backups/zeros3-1
./zeros3 remote backup list -store /srv/zeros3
```

`backup create` requires the store stopped (it takes the exclusive lock),
copies it sparsely with an inventory, verifies every remote object the copy
names (one streamed GET each, no upload) and registers a root that protects
exactly those objects until `remote backup release -id ID -apply`. Roots
never expire. The collector reads the registry under the owner lock and
deletes nothing if the registry or a manifest is missing, damaged, foreign,
rolled back or written by another process. (Manifests are immutable and the
registry holds their digests: a serving owner that has read them checks later
that the bucket still lists the same ones, and reads them again if not.) Restore with `remote backup
restore -artifact DIR -dest NEWDIR -mode MODE`:

- `reader`: a protected, read-only store over the same objects (`serve`
  answers writes with AccessDenied; it never offloads or collects);
- `local`: recalls every body; the result has no remote dependency;
- `owner`: replaces a lost owner (owner epoch + 1; requires
  `-previous-owner-stopped`). The previous owner directory then refuses
  remote writes and deletes.

Restore reads and hashes the artifact once, while copying it, and checks the
copy before it is renamed into place. An interrupted restore leaves
`NEWDIR.restoring-ID`; rerunning the same restore continues it, re-hashing
the files its durable checkpoint names and copying the rest.

`backup create -base EARLIER_ARTIFACT` hard-links each file whose bytes equal
the earlier artifact's registered copy (the store's file and the link are both
hashed) and copies everything else; remote objects are still read back in
full. The base must be a completed artifact that the repository still lists,
on the same filesystem. Linked generations share inodes: they are one local
copy, damage to a shared file damages each of them, and they must never be
edited in place. Neither a linked generation nor any managed backup is an
independent copy of the remote objects; only a bundle or a replica in
another failure domain is.

#### What remote bytes cost

`remote inventory` lists the bucket prefix and reads every backup's manifest,
beside a running server if there is one, and says who still needs each object.
It changes nothing.

- `dead_bytes`: records nothing needs, inside objects the store still reads.
  Cleaning rewrites the live rest and collection then deletes the object.
  `dead_pinned_bytes` are the part a backup keeps.
- `backup_only_bytes`: objects only backups keep. For each backup,
  `alone_frees_bytes` is what releasing just that one frees and
  `through_frees_bytes` what releasing it and every older one frees. Neighbouring
  backups share most objects, so a run of releases can free far more than
  their single figures add up to.
- `missing`: objects a stub or a backup names that the bucket does not list.
  Investigate before anything else.

Online cleaning rewrites a remote object only when the old one can be deleted
and pays for it. It cleans nothing on an unmanaged store or while collection is
on hold (`remote_clean_blocked` in the pass report gives the reason). An object
that a backup names is cleaned only if that still pays after the backup's
expected release, judged by the longest time a released backup was kept; until
one has been released, backups count as kept for good (`remote_clean_pinned`).
Only collection deletes, and it never uses this forecast.

A serving owner lists the bucket at its first collection, after a failed offload
and once a day while it has something to collect; collections in between read
the registry and delete only objects that its own retired sidecars name.

A delete the endpoint refuses (a retention policy, an object hold, a missing
permission) does not stop the others: the collection reports `refused`, exits
with an error, and tries again at the next daily listing. In a bucket with
versioning a delete only adds a marker; `delete_marker_bytes` counts bytes that
stay stored and billed until a lifecycle rule expires noncurrent versions. Soft
delete policies keep bytes in the same way without telling the client. Minimum
storage durations are billed whether an object is deleted early or on time, so
collection does not wait for them.

A copied or moved owner directory refuses destructive remote work until
`remote manage -takeover -previous-owner-stopped -apply`. Releasing a root
lets the next collection (after the grace period) reclaim objects no other
root and no live stub names.

On a store that uses optional representations (store format 6) a filesystem
backup must also include `representations/` (the root files; their components are
ordinary chunks and packs). Portable bundles do not need it: they carry the
authoritative CDC state only, so a restored store is complete without
representations and can rebuild them later.

## Moving a store to a new directory

`zeros3 handoff` moves a local store to another directory (a new disk, a new
path) and makes that directory the writer. The old directory keeps serving
reads and never takes a write again.

```bash
./zeros3 handoff prepare -store /srv/old -dest /mnt/new/zeros3   # optional, while serving
# stop the server, then:
./zeros3 handoff seal -store /srv/old                            # optional: `serve` it read-only meanwhile
./zeros3 handoff move -store /srv/old -dest /mnt/new/zeros3
./zeros3 serve -store /mnt/new/zeros3
```

`move` seals the source, copies what `prepare` has not, reads the whole
destination back and checks it (packs against the SHA-256 their name commits to,
every other file against the source), opens it, and then commits by one durable
write to the source's `HANDOFF.json`. The destination holds the same store: all
history, snapshots, unfinished uploads, tiers and derived state, byte for byte.
A tier root that is a link to another mount becomes a plain directory
(`tier_links_flattened` names it).

- **Before the commit** the source owns the store. After any interruption rerun
  the same `move`, or `handoff cancel` to write to the source again. A staging
  directory `NEWDIR.handoff` never opens; delete it after a cancel.
- **After the commit** the destination owns the store and nothing lifts the
  source's seal. If `move` was interrupted here, rerun it to publish the
  destination. Delete the old directory when you no longer want it.
- Sealed stores carry the feature `handoff1`, so older builds refuse them. The
  destination does not carry it.
- Only the sealed directory itself can move or cancel; a copy of it is refused.
  If its file system comes back under another device number (a remount can do
  this), `cancel -confirm-only-copy` lifts the seal on your word.
- Stores with a remote tier are refused: use a managed remote backup and
  `-mode owner`. Source and destination must both be reachable local paths.
- Protection sets beside the store move with it. A store whose sets are in
  `-domain` directories is refused, because those know one directory as their
  writer: put `PROTECT.json` aside, hand off, put it into the destination and run
  `protect init -adopt` there with the same options. The sets and the metadata generation are kept.
- A sealed or handed-off store answers reads and refuses appends like every other write.
- It needs free space for one more copy of the store, and the write pause
  includes one full read of the destination (about 1 s for 2 GB on the test machine).

### Without stopping the server

The server that has the store open can move it itself, and then goes on serving
from the new directory, in the same process and on the same address:

```bash
export AWS_ACCESS_KEY_ID=... AWS_SECRET_ACCESS_KEY=...
./zeros3 handoff move -store /srv/old -dest /mnt/new/zeros3 -endpoint http://127.0.0.1:9000
# from now on start the server with -store /mnt/new/zeros3
```

- The store is copied and checked while clients read and write, `prepare` is not
  needed. Then writes wait, usually for 0.05 to 0.2 s, while the rest is copied, checked
  and committed. No request is refused; a write that would wait over 30 s gets
  `503 SlowDown`. Reads never wait, and a download that began before the move ends on
  the old directory.
- `-wait 10s` is how long the move waits for writes in progress, such as a slow
  upload. If they take longer nothing changes; try again later or wait longer.
- If anything fails before the commit, the server takes writes on the old directory
  again. After the commit the rules above hold: if the new directory cannot be opened the
  server only reads, and says so.
- If the server dies during the move, start it again on the old directory (it is
  read-only if it was sealed) and repeat the command, or stop it and use `move` without
  `-endpoint`. **Change the service's `-store` when the command has succeeded**: a restart
  on the old directory serves old data, read-only.
- Run the command on the server's machine as a user who may write to both
  directories. S3 credentials alone cannot move a store.
- Open volume and file tree sessions are committed and end, as at a restart; clients
  open them again. Servers with `-nbd`, `-mount` or `-mount-rw` refuse: stop them.
- What the server proved during the same command is not read again while writes wait,
  unless the file changed. `move` without `-endpoint` reads everything again.
- Memory use can grow while both directories are open.

**A source that cannot be read or stopped cannot be handed off.** Restore a
bundle or a backup instead. That is a new, independent store: nothing stops the
old one from taking writes if it comes back.

## Upgrades

Before upgrading:

1. stop the existing server cleanly;
2. record the current version or commit;
3. keep a backup appropriate to the value of the data;
4. preferably keep a verified full bundle for critical state.

Then install the newer binary, open the store, and run:

```sh
./zeros3 doctor -store /srv/zeros3
```

or:

```sh
./zeros3 verify -store /srv/zeros3
```

Only after that should you enable features that may raise `FORMAT.json`.

Stores whose authority bodies were written by B3 can hold zstd recipes with a
reach table without the `cxreach` feature, so a build that knows only `cxseek`
opens them and then fails those reads. With the server stopped, run
`zeros3 authority features -store DIR` to list the features the committed bodies
need but `FORMAT.json` lacks, and add `-apply` to record them (only `FORMAT.json`
changes). Builds that predate a recorded feature then refuse the store at open.

Opening an older store with a newer binary does not upgrade it. Enabling optional
representations (`zeros3 serve -representations shadow|prefer`) raises the store to
format 6 only when the first representation root is published (a store still below
format 5 also gets its empty warm/cold tier roots at that moment). Turning the
setting back to `off` never downgrades the store; roots already present stay
understood by every maintenance command (verify, gc, compact, repack, tier,
history prune), they are just not created or read. Binaries that predate format 6
refuse such a store at open.

`-representation-build deferred` (with `-representation-workers N`, default 1, and
`-representation-queue M`, default 256) moves the construction work off the PUT: the
PUT is acknowledged after the authoritative commit and its representation appears
later, built by at most N background workers. It changes no format level and no
wire behaviour. Work still queued when the server stops is abandoned (those objects
stay CDC-only until the same content is written again); stop the server before
`gc`, `repack`, `compact` or `versions prune` as usual.

Model (Safetensors/GGUF) publication raises format **7**, including a Model child
under another representation. Format-6 binaries refuse these stores even when
creation is switched off. Retirement does not lower the floor. Old sync/replicate
clients can use a compatible server; full/delta portable bundles omit optional
roots and import without inheriting the source capability floor.

Model analysis bounds metadata, candidate bases, tensor counts and inspection
work, uses 256 KiB residual windows and at most three tensor hops, and falls back
to CDC for unsupported inputs or failed proof. Reconstruction shares an aggregate
budget across derived readers: 1,048,576 steps, 64 MiB of recipe/member metadata,
and at most 16 times the root length plus 64 MiB of decoded intermediate bytes.
Range reads charge their actual window, not the whole referenced tensor.

Supported SST/Parquet publication raises format **8**, including nested kinds.
This build retains Model decoding; Model-only format-7 binaries refuse local opens
of a format-8 store. Supported SST layouts use none/Snappy/Zstd; LevelDB creation,
Pebble format 7 and unsupported LZ4 remain CDC. Parquet supports the tested flat
encodings and exact opaque regions; all-opaque/unsupported files use CDC.
Analysis bounds source and declared decoded inspection to 1 GiB, block/page
scratch to 16 MiB and components to 32 MiB. Synchronous exact-Zstd inspection
is capped at 4 MiB decoded /512 frames for SST and 128 MiB /1024 pages for
Parquet; excess uses CDC.
Retained SST command/block metadata, Parquet page headers and planned layouts
have cumulative budgets before retention. These creation caps do not disable
decoding of existing proven roots. Public GET/ranges may use ordinary
CDC; private representation range amplification remains workload dependent.

A newer binary can open supported older store levels. A feature that requires a
newer reader raises the store format before publishing state that the old
reader could misinterpret.

### Downgrades

Do not edit `FORMAT.json` to force a downgrade.

If a newer feature has raised the store to a format an older binary does not
understand, refusal is the intended behavior. Use logical export or transfer
into another compatible store instead.

## Reclaiming space

Logical root retirement and physical deletion are separate operations.

### Running out of disk

`serve` keeps a free-space floor (`-reserve-free-mib`; default 1% of the
store root's filesystem, at least 4 and at most 256 MiB; 0 turns it off).
Object payloads (`PutObject`, `UploadPart`) that could cross it are refused
with `507 InsufficientStorage` before their bodies are read, counting bodies
still in flight. The floor is headroom for what frees space: DELETE, multipart
abort, history prune and online maintenance, which still run there. Maintenance
always deletes dead files and fully dead packs; it defers a rewrite whose
replacement pack would cross the floor (`space_deferred` in its report). The
remote page cache and the plan cache stop growing and give space back at twice
the automatic floor, and `remote recall` refuses a pack that would cross the
floor. If something outside the store takes the last blocks, writes fail with
507 and the journal rolls back; once space is freed the same process accepts
writes again (a failed journal `fsync`, unlike `ENOSPC` on write, still
requires a restart).

Memory for uploads follows `-max-concurrent-uploads` (default 4 per CPU, at
least 8): further `PutObject`/`UploadPart` bodies wait their turn, buckets
(or budget scopes) sharing the slots and each in order, for up to 30 s and then
get `503 SlowDown`, which SDKs retry with backoff.
Each running upload holds a few MiB of chunking, digest and pack buffers.
GET memory is not bounded by this setting.

### Budgets for buckets and prefixes

`serve -budgets FILE` limits what named scopes of the namespace may hold, and divides the upload slots among them. It is a
policy among users who trust each other: there is one credential, and a budget is no access control.

```json
{"version": 1, "scopes": [
  {"name": "builds", "members": ["ci", "shared/builds/"], "max_bytes": "200GiB", "max_objects": 500000, "max_uploads": 8},
  {"name": "models", "members": ["models"], "max_unique_bytes": "2TiB", "max_staged_bytes": "100GiB"},
  {"name": "web", "members": ["web"], "max_retained_bytes": "50GiB", "reserved_uploads": 2},
  {"name": "rest", "members": ["*"], "max_bytes": "20GiB"}]}
```

A member is a bucket, a bucket with the beginning of its keys, `owner:NAME` for the buckets of a recorded owner (see "Owners"), or `*` for what no other scope names; the longest that
matches a key counts. An owner's buckets count from the moment they are its own, also one it makes below its prefix, and until it is detached; a bucket that a scope names itself stays with that
scope. An owner that the store does not have yet has none. `budgets status` lists them as `owner_buckets`. Every limit is optional, and 0 lets nothing grow.

| limit | counts | room comes back by |
|---|---|---|
| `max_bytes` | visible objects, parts of open multipart uploads | DELETE, a smaller overwrite, abort |
| `max_objects` | visible objects, open multipart uploads | DELETE, abort |
| `max_retained_bytes` | the bytes of `max_bytes` and every retained version | history prune, abort |
| `max_staged_bytes` | parts of open multipart uploads | complete, abort |
| `max_unique_bytes` | distinct chunk bytes of visible, retained and snapshot content and of parts, before compression | prune, snapshot delete |

- **Which one.** Every overwrite and DELETE keeps the old version until it is pruned, so `max_bytes` alone does not bound
  the disk; `max_retained_bytes` does, and `max_unique_bytes` does it without charging a scope for what it shares with itself.
  None depends on other scopes. Manifests, journal, garbage, volumes, file trees and streams are charged to nobody:
  the free-space floor above remains the guard of the disk.
- **Refusals** come before the body is read, except from native sync, whose chunks travel before its commit is checked.
  `403 QuotaExceeded`: something must be deleted, pruned or raised first. `503 SlowDown`: only uploads in progress or an old
  measurement are in the way, and SDKs retry. An upload that was admitted has its room until it ends, and a multipart upload
  whose parts were taken always completes. DELETE, abort, prune and whatever else does not grow the scope always work, also
  above a limit that was lowered. A budget never deletes anything.
- **Unique bytes are measured by a scan** like that of `stats`, at the start and when what was committed since might not fit.
  Requests that need a scan wait for it up to 30 s. Scans take at most a tenth of the time, so in a large store that is
  nearly full, writers may see `503` for some minutes.
- **Upload slots** (`-max-concurrent-uploads`) that become free go to the waiting scope with the fewest for its `weight`, with or
  without a policy; a bucket in no scope counts as one. `max_uploads` caps a scope, and `reserved_uploads` keeps slots free
  for it, which then nobody else uses.
- **Changing it.** Replace the file (write a new one and rename it): uploads and `budgets status` notice within about a second. A
  file with a mistake changes nothing, and the status says why. Usage is taken from the namespace at every start, and
  nothing about budgets is stored. Offline commands that write into the store are not limited.

```sh
zeros3 budgets check -store ./zeros3-data budgets.json    # what the scopes hold now, unique bytes included; exit 1 if over
zeros3 budgets status -endpoint http://127.0.0.1:9000     # used, reserved, refused, slots
```

### Append workloads

Logs and telemetry can be appended (`zeros3 append - s3://bucket/key`, or PutObject
at `x-amz-write-offset-bytes`). For a durable reply per small batch this needs one
object instead of one per batch. To keep it cheap:

- The object's length matters little in a store with paged manifests (created by this
  version, or served with `ZEROS3_MANIFEST_PAGES=on`, after which older builds refuse the
  store). In an older store start a new object every 8 to 32 MiB: every append rewrites the
  whole manifest, and the first append after a restart reads the whole object.
- An append reads the object once when its root holds no digest state: after a multipart
  upload, or a restart or copy while the object is short (under 64 to 512 chunks).
- Send as many records per append as the acceptable delay allows. Each append that
  is published alone has a fixed cost of one manifest and one journal frame, and shares its
  fsync with whatever else is being written. Joining the records in the client is the cheapest form.
- Where that is not possible, or replies take long to travel, keep several appends of one object
  under way: each names the one before it, and those that arrive during one commit are published
  together ([protocol](./ZEROS3_PROTOCOL.md#append)). `zeros3 append` does so by itself.
- Run online maintenance (`serve -maintenance all`). Superseded manifests and
  pieces are garbage until it collects them.
- Take a snapshot for a prefix that must stay available. Appends keep no history
  version. The journal frame of a superseded append (about 75 bytes) goes when the
  journal history is folded.

- **Builds from DF143 up to DF175 could store an appended chunk under a wrong digest** (fixed in DF177): when a body below 1 MiB ended a chunk that began in earlier
  appends and was exactly as long as the body, as a full `-batch-bytes` of 256 KiB can be. Such an object cannot be read past that chunk, and a restart can cut
  the segment off there, with later writes. Run `verify -deep` on stores that took appends with them. The bytes cut off are in `tmp/seg-torn-*` until maintenance removes them.
- A producer that must survive its own restart passes `-operation-id` (one ID per run,
  the same input): run again, the command skips the batches that were applied.

### Retire history

Review retained versions first. If older history is no longer needed, run a
dry-run prune:

```sh
./zeros3 versions prune   -store /srv/zeros3   -bucket my-bucket   -keep-last 3
```

Apply only after reviewing the plan:

```sh
./zeros3 versions prune   -store /srv/zeros3   -bucket my-bucket   -keep-last 3   -apply
```

A version that carries the receipt of an operation ID
([protocol](ZEROS3_PROTOCOL.md#operation-receipts)) stays for 24 hours and 15 minutes
whatever the criteria say, so that a retry finds it. The plan counts such versions as
`receipts_retained`. Clients that send no operation IDs are not affected.

Pruning removes history roots, not chunk bytes.

### Versions for S3 clients

A bucket keeps object versions for S3 clients once one asks for it, for good ([S3_COMPAT](../S3_COMPAT.md#object-versions)):

```sh
aws --endpoint-url "$URL" s3api put-bucket-versioning --bucket data --versioning-configuration Status=Enabled
aws --endpoint-url "$URL" s3api list-object-versions --bucket data --prefix set/
rclone copy --s3-version-at 2026-12-01T00:00:00Z zeros3:data/set ./as-of-december       # a state of the whole prefix
```

- Nothing expires unless a [lifecycle rule](#lifecycle-rules) says so. `versions prune` and `serve -maintenance-keep-versions N` drop the oldest versions *and delete markers* of every key beyond N (the object itself is
  not counted); so do clients that delete by version ID, on the running server. Content goes with the next collection or repack.
- A key can have very many versions, but each overwrite of a key that was not written lately reads its whole list, and so does each page of a listing: 20 ms a page at 40,000 versions.
- `zeros3 versions` shows delete markers as such. `zeros3 restore` makes a new version, as a copy does.
- The first such bucket marks the store with `objectversions`: builds before DF196 refuse it, and there is no way back.

### Lifecycle rules

A bucket's rules say what expires, and the running server carries them out ([S3_COMPAT](../S3_COMPAT.md#lifecycle-rules)). They are set by any S3 client or by `zeros3 lifecycle`,
which reads the JSON of the AWS command line and XML:

```sh
cat > rules.json <<'EOF'
{"Rules": [
  {"ID": "logs",    "Status": "Enabled", "Filter": {"Prefix": "logs/"}, "Expiration": {"Days": 30}},
  {"ID": "history", "Status": "Enabled", "Filter": {"Prefix": ""},
   "NoncurrentVersionExpiration": {"NoncurrentDays": 90, "NewerNoncurrentVersions": 3},
   "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}}]}
EOF
zeros3 lifecycle plan -endpoint "$URL" -bucket data -rules rules.json                             # what would go now, by rule; changes nothing
zeros3 lifecycle plan -endpoint "$URL" -bucket data -rules rules.json -at 2027-02-01T00:00:00Z    # and then, of what is there today
zeros3 lifecycle put  -endpoint "$URL" -bucket data rules.json                                    # overdue things go at once
zeros3 lifecycle status -endpoint "$URL"                                                          # last pass of each bucket, what it removed, when the next is due
```

- **A deletion by a rule is a deletion.** What `Expiration` ends can be brought back while it is retained; a version that `NoncurrentVersionExpiration` ended cannot. Snapshots keep what they captured. Look at a plan first.
- **Space** comes back in two steps: rules end roots, `serve -maintenance` (or `gc` and `repack`) removes content. Room in [budgets](#budgets-for-buckets-and-prefixes) is there at once.
- **No flag is needed**, and `-maintenance` may be off. A pass reads the namespace below the rules' prefixes only, about half a second per million objects and versions. It runs at a midnight UTC
  if something it saw falls due or the store was written to, takes a quarter of the time at most, and logs one JSON line if it removed something. `POST /_zeros3/v1/lifecycle` (`lifecycle run`) starts one now.
- What is being restored or moved when its time comes is tried again after ten minutes (`refused`). `skipped` counts objects that cannot be read and keys that are not UTF-8: rules leave them alone.
- **A store that is not served** keeps everything. `lifecycle run -store DIR` carries the rules out offline, `lifecycle delete -store DIR -bucket B` removes them before a server starts.
- Ages are measured with the clock of the host. One that is far ahead ends things too early.
- `-maintenance-keep-versions` and `-maintenance-abort-multipart-*` go on working beside rules.
- The first rules mark the store with `objectlifecycle`: builds before DF203 refuse it.
- **Transitions** (DF241) send what they cover to a tier: `{"Transitions": [{"Days": 30, "StorageClass": "STANDARD_IA"}]}` to warm, `GLACIER_IR` to cold,
  `NoncurrentVersionTransitions` the same for retained versions. Nothing is rewritten when it falls due: the next placement pass (`serve -maintenance-placement`,
  `tier rebalance -apply`) moves the bytes, and `lifecycle plan` counts what has each class (`classes`). Once a day the placement graph is built again for the new
  day, a full scan. Clients see the class in listings and in `x-amz-storage-class`. `GLACIER` and `DEEP_ARCHIVE` are refused: this store keeps objects readable.

### Lifecycle of generations

Old generations of volumes, file trees and record collections can end by rules, as objects do (DF241). The rules are a file of the store; `serve` carries
them out at midnights UTC and when they are set:

```sh
cat > generations.json <<'EOF2'
{"rules": [
  {"id": "trees",  "kind": "tree",   "noncurrent_days": 30, "newer_noncurrent": 5},
  {"id": "ci",     "owner": "ci",    "noncurrent_days": 7},
  {"id": "golden", "root": "VOLUME-UUID", "noncurrent_days": 365}]}
EOF2
zeros3 lifecycle generations plan -endpoint "$URL" -rules generations.json -out plan.json   # what would end, what stays and why, what that releases
zeros3 lifecycle generations put  -endpoint "$URL" generations.json
zeros3 lifecycle generations run  -endpoint "$URL" -plan plan.json -max 100               # or let the server do it; then gc and repack
zeros3 lifecycle generations status -endpoint "$URL"
```

- **Which rule.** The most specific one that selects a root: by its ID, then by owner and kind, by owner, by kind, then a rule for all. A generation ends at the midnight
  UTC after `noncurrent_days` have passed since the next one was published; the newest `newer_noncurrent` older ones stay. The newest generation never ends.
  Capture series are left to `capture prune`, and owners' records to their owners.
- **What stays, and why.** A generation that a capture names (also a capsule, a workspace's or a derivation's capture), that a tree has in common with a branch of
  it, that a pool keeps here, or that a view or another reader reads now stays; the plan names each with its reason (`held`), and a run decides again at each
  removal. A plan made by a second process beside a server does not see that server's readers; the run does.
- **What it releases.** `released` is measured by the scan of `zeros3 usage` with the ending generations as one owner: `unique_bytes` exactly, and the local and
  remote bytes the store allocates to those records now, which `gc` and `repack` give back. Nothing in a plan is a prediction. `-measure=false` leaves the scan out.
  `repack` rewrites a pack only below `-max-live-percent` (50) of live bytes, so part of it may stay until a later repack (3.2 of 70.7 MB in the DF241 lab).
- **A plan is a bound.** `run -plan` removes only what the plan named and the rules in force still end, at the commitments the plan saw; what changed since is
  reported as `kept`, with its reason. `-max N` bounds a run; any run can be cut and run again.
- **Cost.** A plan reads the generations of the roots that rules select, the captured generations and every tree's head once: 1.5 s for 2,000 trees of
  three generations; a run then removes about a thousand generations a second (DF241 raw/plan-roots.txt).
- The rules are `GENERATION_RULES.json`; older builds see no rules and keep everything. They travel in recovery plans, handoffs and the metadata copies of `protect`,
  not in archives or bundles (which hold roots, not stores).

### Following changes

An index, a backup or a cache of a bucket reads what changed instead of listing it again ([protocol](ZEROS3_PROTOCOL.md#change-feeds)):

```sh
zeros3 changes -endpoint "$URL" -bucket data -cursor data.cursor            # what changed since the cursor in the file (first time: all that is retained), and the new one
zeros3 changes -endpoint "$URL" -bucket data -cursor data.cursor -follow    # and go on, waiting for each next change
zeros3 changes snapshot -endpoint "$URL" -bucket data -versions             # the objects and versions now, and a cursor to go on from
zeros3 changes mirror -endpoint "$URL" -bucket data -dir /backup/data       # a backup that follows the bucket: mirror.json and blobs/ by SHA-256
zeros3 changes status -endpoint "$URL"                                      # what a cursor can still be before; also -store DIR, beside a server
```

- **Exit status 3** means the cursor is no longer good: history was folded (`ChangesExpired`) or it is of another journal (`ChangesForeign`). Start again from `snapshot`;
  `mirror` does by itself, and fetches only what differs.
- A consumer applies the events of a commit together (up to `end`), and after a restart skips what it applied, by `(seq, i)`. The feed is read at least once; applying
  idempotently is the consumer's part.
- **Retention:** every change since the newest folded run. Folds keep superseded roots' net effect only and run where a third of the history is superseded, so a
  consumer that is far behind may have to start over. `serve -changes-keep BYTES` keeps that much of the newest journal whole: as much more history is stored.
- A put names the object's version, so a consumer reads exactly it where the bucket keeps versions; elsewhere it reads with `If-Match` and the next change of the key
  settles what was overwritten meanwhile (`mirror` keeps such keys `pending`).
- A tree or volume published by itself, outside a transaction, is no change of the feed: its generations are listed as ever (`tree generations`, `volume generations`).

### Followers

A second server can serve a bucket's reads at the source's generations ([protocol](ZEROS3_PROTOCOL.md#followers)):

```sh
zeros3 follow run -from "$SRC" -to "$FOLLOWER" -bucket data -follow        # first the source's state, then every commit; -to-access-key/-to-secret-key for the follower
zeros3 follow status -to "$FOLLOWER"                                        # generation, cursor, when last confirmed, the last check
zeros3 follow check -from "$SRC" -to "$FOLLOWER" -bucket data               # both at one generation: state, versioning and rules (exit 1 if they differ)
zeros3 follow get -from "$SRC" -to "$FOLLOWER" -bucket data -key k -read latest   # the source's head as the minimum; also min:N, stale:10m
zeros3 follow stop -to "$FOLLOWER" -bucket data                            # the follower becomes an ordinary bucket: writes, and its rules run here
```

- The bucket must not exist at the follower. It takes no writes there and does not run its lifecycle rules: their removals come from the source.
- `latest` and `min` wait at the follower, then read at the source; `stale` never leaves the follower. Nothing is read at an older generation than asked.
- A follower that falls behind folded history, or whose source pruned what a commit needs, is brought to the source's state again (`resyncs`). A source moved by
  `handoff` is followed on at its new address with the same cursor.
- A follower that was cut off while applying is `applying`: its own feed shows how far it went, and the next run applies the rest once.

### Garbage collection

Inspect unreachable data:

```sh
./zeros3 gc -store /srv/zeros3
```

Apply:

```sh
./zeros3 gc -store /srv/zeros3 -apply
```

GC removes unreachable loose chunks and fully dead packs. If authoritative
liveness cannot be established safely, destructive GC refuses to proceed.

Small objects live in segments that seal into ordinary packs (see
`docs/ARCHITECTURE.md`). `gc`, `repack`, `compact` and tier operations seal the
open segment first, so a pack that mixes live and dead small objects is reclaimed
by `repack`, not by `gc` (which removes a pack only when every record is dead).
A record that a failed or conflicting write left behind is dead data of that
kind. The torn bytes a crash cut from a segment are kept in `tmp/seg-torn-*` and
removed with the other staging leftovers.

### Repack

Partly-live packs are immutable. Repack creates verified replacements
containing the live records.

Dry run:

```sh
./zeros3 repack -store /srv/zeros3
```

Apply:

```sh
./zeros3 repack -store /srv/zeros3 -apply
```

By default repack rewrites only packs that are less than 50% live, so it writes
at most as many bytes as it frees. `-max-live-percent 80` also rewrites packs
that are up to 80% live: it frees more, but writes up to four bytes per byte
freed (a pack that is a fraction L live costs L/(1-L); measured on 4 KiB objects
with random deletions: 2.0 at 30% dead, 5.9 at 10% dead with a 100% threshold), so
use it when space matters more than the I/O.

Packs written by direct ingest hold raw records and stay raw while every record in
them is live. `-recompress` (with `-compression auto`) also rewrites such fully live
packs so their records are deflated when that saves space; use it on cold stores, and
after `authority migrate` + `gc -apply`, so that the retired CDC copies and the new
components are compared on the same compressed footing. It also rewrites packs of older
builds whose coded records a sample shows to shrink by `-raw-min-benefit` as table
records (CSV, logs, tables of mixed fields); nothing else codes those again. Records that came compressed (`-wire-link-mbit`,
replicas, `gocache`, bundles) are kept as they came at first. A plain `repack -apply` also rewrites their packs when coding
the records together would free `-raw-min-benefit` of the pack. A pack whose raw records are
incompressible can be rewritten identically by every run. The experimental
`-keep-unchanged` flag verifies and retains a fully live pack when the
planned batch has the same tier and ordered records and every raw or DEFLATE
payload would be written identically. This avoids staging an identical pack. It applies
with `-recompress -compression auto` and ordinary non-restartable encoding.
Changes in order, compression, liveness or batch boundaries use the normal
replacement path.

### Online maintenance

`zeros3 serve -maintenance gc|all` reclaims space without stopping the server:
`gc` removes unreachable loose chunks and manifests, orphan representation roots
and authority bodies, and packs with no live record; `all` also rewrites packs
whose live share is below `-maintenance-max-live-percent` (default 50).

```sh
./zeros3 serve -store /srv/zeros3 -maintenance all -maintenance-interval 1h \
  -maintenance-max-source-packs 8 -maintenance-keep-versions 3
```

`-maintenance-interval 0` runs passes only on request. An authenticated
`POST /_zeros3/v1/maintenance` starts a pass; `GET` returns the status and the
last pass report (JSON: mark and reconciled journal sequences, packs retired and
written, bytes reclaimed, items kept because a request referenced them, waits
and the reason a pass deferred). Every pass is also logged as one JSON line.

The maintaining server must be the only writing process: it holds the writer
lock (a flock on `chunks/`) exclusively, so another `serve`, `restore` or
exclusive command of this build refuses to open the store, and the server
refuses to start beside one. Read-only opens (`stats`, `verify`, `doctor`,
`repair`, bundle export) stay allowed and hold the reader lease (a flock on
`journal/`); while one is open, a pass retires packs from the locator but leaves
the files until it closes, and the next pass removes them. Binaries older than
B4 take neither lock: do not run them against a maintained store.

Passes are bounded (`-maintenance-max-source-packs`, `-maintenance-max-deletes`)
and wait at most `-maintenance-wait` for in-flight requests before deferring.
A crash during a pass leaves redundant packs or files, never a missing one; the
next pass collects them. Offline `gc`, `repack` and `compact` are unchanged.

### Global representation-graph optimization (research, B6)

`authority optimize` plans every in-scope content's representation jointly
(exact shared-closure storage, record-file blocks, a calibrated read-cost
model) and, with `-apply`, publishes the changed records through the ordinary
authority path: each record is proven against the durable store first, bases
before dependents. It needs the exclusive store lock like `migrate`; an
interrupted run leaves a valid graph and a rerun converges. Run `gc` first
(orphan records are treated as dependents) and `gc`/`repack` after to reclaim.
No store format or feature changes. Results: `testing-harnesses/next/b6/README.md`.

```sh
./zeros3 authority optimize -store /srv/zeros3 -profile archive -order oldest   # plan (JSON report)
./zeros3 authority optimize -store /srv/zeros3 -profile mixed -apply -pareto 0,20,400
```

Under `archive` the plan prices what contents share through the reference of
their pack as stored once (`shared_bytes` in the report); rewrite packs after it
(`repack -apply`, or online maintenance) to realize that price.

Profiles: `archive` (bytes only), `mixed` (sparse and whole reads priced),
`hot` (reads at most 2.5x / 2x the CDC read, depth 1). `-read-weight`,
`-read-budget` and `-locality` override them; the newest version of each
multi-version key stays CDC unless `-order oldest` or `-archive`.
Under `mixed` one millisecond of a first whole read is worth 4 KB of storage
(`-whole-read-weight 4`; 1 is the rule before DF129), and a delta's whole read
is priced by the program it decodes. A version that shares little with its
history therefore becomes a second root instead of a slow delta.
`-locality` (default 32) is the COPY slack each pair's program is generated
with; a list such as `0,32,256` also trials the others, at about their share
of the pass's CPU, for at most a fraction of a percent of the objective.

Candidate discovery (B7) defaults to `-discovery region`: sampled positional
fingerprints rank bases by the target bytes they hold outside chunks other
contents already share, complementary 2-4 base sets are offered when their
program pays for each extra base, large bases (over 32 MiB) are indexed with
one COPY anchor per `-anchor-bytes` (8; at most 8 Mi anchors, a 128 MiB
table), and representation candidates are built in memory and constructed
for real only when selected. `-discovery sketch -anchor-bytes -1` is the B6
behaviour. Fingerprints are derived per run, never persisted, and never
decide bytes: every selected record is re-encoded and proven at apply.
Results: `testing-harnesses/next/b7/README.md`.

`-canonical` (B8) lets gzip, zstd and ZIP containers share their decoded
content: each container becomes an exact replay recipe whose plaintext is a
separate body (keyed by the plaintext's SHA-256, named by no namespace entry),
and that body takes any form the optimizer offers, including a delta against
another container's plaintext or a raw object holding the same bytes. The
first canonical record raises the store feature `canon`; older builds then
refuse the store. Replayed reads cost tens of milliseconds for 4 KiB, so the
mixed and hot profiles usually refuse them; use the archive profile for cold
release archives. `-codec-replay` is the pre-B8 nested replay. Results:
`testing-harnesses/next/b8/README.md`.

Recipes name the compressor when they know it (DF174): zlib levels 4-9 (GNU gzip, CPython, Ruby, Java), the zlib of
Node.js, Go up to 1.26 and miniz_oxide (Rust). Such a recipe takes about 0.1-0.5% of a large gzip stream instead of 2-5%; many small
ZIP members take 1-2%. The first record that holds one raises the store feature `dflexact`, and older builds then refuse the
store. Other compressors keep the general recipe. A gzip file of several members (Alpine packages, eStargz layers) is replayed too.
Results: `testing-harnesses/deep-frontier/DF174/README.md`.

Authority records are published into append-only group files instead of one file each (B9; the native
default since DF91, `-record-groups` on migrate and optimize is kept and implies it). The first grouped
publication durably raises the store feature `recgroup` before its frame is written, so builds that predate
grouping refuse the store; record files a store already holds keep reading beside the groups and need no
migration. `ZEROS3_RECORD_GROUPS=0` keeps publishing record files while the store has no `recgroup`.
`authority groups -enable` raises `recgroup` and moves existing record files into groups, `authority groups
-disable` writes them back as files and lowers it (for a downgrade; a grouping build raises it again at its
next publication unless `ZEROS3_RECORD_GROUPS=0`). A damaged frame is reported by verify and never rewritten
implicitly: after the content is repaired, `-disable` then `-enable` rebuilds the groups without it. `gc`, `repack` and online
maintenance retire grouped records by tombs and rewrite groups below 75% live. `-executables` (B9, with
`optimize`) adds normalized ELF/PE x86-64 Go executables (feature `exenorm`). `ZEROS3_WINDOW_CACHE_MIB`
sizes the in-memory window cache (default 32 MiB; 0 turns it off). It holds decoded windows of replayed bodies, and
since DF134 the 4 KiB blocks that served reads returned when producing them was expensive: of ranges up to 64 KiB of
any object, and of whole objects and long aligned ranges only when a read that cost 10 us per KiB or more (in practice
a replayed archive) is repeated. Blocks are checked by CRC-32C, expire after 30 s like cached chunks, and leave with
their manifest; whole objects are still checked against their digest. Nothing is written to disk.

### Bounded indexed optimization (research)

After building a similarity generation with `authority index-build -apply`,
use `authority optimize -max-targets N -indexed-discovery` to supplement
local candidates with earlier same-bucket versions. The optimizer verifies
the catalog, posting runs and the stored journal prefix, then resolves each
hint against the current graph. The delta encoder and publication proof
verify exact content.

A verified generation remains useful after new journal entries. Run
`authority index-refresh -apply` to add later content and reconcile retired
entries. Discovery continues locally if the generation is missing or fails
verification. Archived and canonical versions can have different sketch
recall, so compare a bounded policy with a full optimize on representative
histories before using it for unattended archive maintenance.

### Restartable records and reconstruction layout (research, B5)

Both are opt-in and change only physical placement; reads stay byte-exact and
SHA-256-verified. Results: `testing-harnesses/next/b5/README.md`.

```sh
./zeros3 repack -store /srv/zeros3 -apply -recompress -record-blocks 32   # convert
./zeros3 repack -store /srv/zeros3 -apply -layout recon                   # relayout families
./zeros3 serve ... -maintenance all -maintenance-record-blocks 32 -maintenance-layout recon
```

`-record-blocks 32` (also on `compact`) writes compressible records longer than
32 KiB as restartable records: independently decodable 32 KiB blocks, each with
its own SHA-256, primed with a 32 KiB dictionary that every such pack holds twice.
Ranged reads of up to 1 MiB decode only the blocks they need; storage grows about
2-3% on compressible data. The first such pack records store feature `packblk`:
builds without it refuse the store, and the feature is never removed. With
`-recompress`, repack selects packs holding single-stream records longer than one
block, so a converted store is not selected again for that reason. Online passes
write blocked records only into the packs they rewrite anyway.

`-layout recon` probes authority families with sparse reads through the normal
resolver, places each delta piece by the base offsets its reconstructions read,
and rewrites a family's packs only when the estimate (128 KiB windows per probe)
improves by 15%; a relaid family is not selected again. Planning reads about
1,000 probes per 60 MB family (2-3 s). On the measured SSD-backed store it did
not reduce latency: keep it for evaluation, not as a default.

### Maintenance parallelism

`stats`, `verify` (including `-deep`), `doctor`, `gc`, `repack` and `compact`
read and check manifests and chunks on a bounded worker pool, one worker per CPU
up to 8. Set `ZEROS3_MAINT_WORKERS=1` (any number from 1 to 64) to limit them,
for instance when running `verify` beside a live server. The read-only commands
open the store without taking ownership: they never modify the journal, a
segment or a pack of a running server.

## Compaction and compression

Compaction moves live loose chunks into immutable packs:

```sh
./zeros3 compact -store /srv/zeros3
```

Locality layout is the default.

Large known-size uploads may already be directly packed, so compaction is most
useful for small-object workloads, unknown-size paths, bundle/repair/bulk
imports, and older loose stores.

Online maintenance (`-maintenance all`) packs loose chunks too, once the space
they hold back pays for the work, in bounded passes that follow each other until
the backlog is gone. Loose chunks that neither compress nor waste a quarter of
their blocks stay loose until they have rested for four days and there is 1 MiB of them: packs are searched for what
they repeat of one another, loose files are not. It does not raise the store format: an existing empty
store that a bundle was imported into stays as imported until its first write
or a `compact`. (A store the import creates is packed from the start.)

New stores name packs of raw records by their index (store feature
`packroot1`), which saves a hash pass over every uploaded byte. Builds before
DF130 refuse such a store. `ZEROS3_PACK_FORMAT=2` at creation keeps a store
they can open; `repack -apply -pack-format 3` moves an existing store later.

A compressed hot or warm pack whose records repeat each other's content carries
a reference built from those repeats, and stores the records relative to it
(store feature `packref2`). Collections of related files gain most: versioned
schemas, locale files, build flavours of one library. The reference belongs to
its pack and goes with it. A reference of more than 128 KiB starts with an anchor
of 32 to 64 KiB, what its parts have in common, and the rest is in units of 8 KiB
coded against that (store feature `packref3`). The first read of a record in a
process decodes the anchor and the units it copies from; later reads find the
anchor in memory (reference pages and units: at most 16 MiB, a 32nd of
`GOMEMLIMIT` if that is less). Smaller references, and those written by builds
before DF194, are 64 KiB pages that are decoded whole. Builds before DF137 (DF194
for `packref3`) refuse a store once it holds such a pack; `ZEROS3_PACK_REFERENCE=off` keeps maintenance
from writing them, and packs written before stay readable. Packs with DF132's
form (`packref1`) stay readable and take the new form when they are rewritten.

Online maintenance also rewrites sealed hot packs together when they repeat one
another, as the packs of successive releases do: at once when the rewrite is
expected to free a quarter of the bytes it reads (`repeat_merged` in the pass
report). It obeys the pass limits on source packs, rewritten bytes and pack size.
A rewrite (online or `repack`) writes a pack for each family of related content of
1 MiB and more, so a store that holds many collections has more and smaller packs
than its size alone would give, and a release of one family leaves the packs of
others alone.

Smaller savings wait until they have paid (`rent_paid`, `rent_gain_bytes`): a
sealed hot or warm pack whose rewrite would free at least a sixteenth of it, by
coding raw records or by storing repeated content once (also in packs of records that came compressed from a client or a bundle), is
rewritten when the bytes held back times the days they were held reach two days of the pack's size:
after ten days for a fifth, a month for a sixteenth. What requests read of a raw
pack, or of one whose records are as they came, counts against it, so a pack read whole several times a day stays as it is. The
idle runner wakes for the next such pack (`rent_due`).

Dead records alone do not cause records to be coded again. Their pack is trimmed (`trimmed_packs`): the
stored records that live are copied as they are, proven while they are copied, behind
the reference they were coded with. A copy costs a tenth of a rewrite or less and is due sooner:
a pack a fifth dead after three days if its content does not compress, after
six if it compresses six times. Below `-maintenance-max-live-percent` it is due at once. The
part of a reference that served only dead records stays with the pack; it is counted
as space a rewrite would free, and when that rewrite turns out larger than the copy, the copy is kept. `-maintenance-recompress-raw=false`
turns this off with the rest of raw compression.

What passes learn about packs (sampled savings, sketches of repeated segments, rent) is kept in
`plan-cache/packs`, so a restart reads nothing again. The file is disposable:
without it packs are looked at once more and raw savings are counted from the pack's file time.

With `-maintenance optimize`, each change makes its key family (the directory of the key) due for one
slice of the optimizer, and a family counts as settled once a slice leaves it as it is. What is settled is kept in
`plan-cache/progress` with the journal position it holds for. A restart continues from there (`resumed` in the
`optimize` part of `GET /_zeros3/v1/maintenance`): it adds the families the journal names after that position, also
after a crash, and looks at nothing else. Without a usable file (deleted, another build or policy, more than 64 MiB of new
journal, history folded past the position) the whole store is due once. The file holds no data and may be deleted.

A slice also looks for contents of 32 KiB and more that resemble what arrived, anywhere in the store and under any name (releases
in directories named by commit, branch or tenant), and plans the closest with it (`nominated` in the slice's report). It
compares small sketches, some 0.3 KB a content, kept in `plan-cache/kin` (at most 64 MiB, then the oldest go). That
file is disposable as well: without it such matches wait for the next slice over the whole store, which writes it again.

A slice over the whole store otherwise only drops the cached analysis of removed contents. It runs when those
bytes (`dead_cache_bytes`) have been held for as long as the slice costs (`sweep_due`; a MB held for a day pays for 70 ms),
at once when they are half of the plan cache, and after a snapshot was deleted. Until then the plan cache is larger
than it has to be; it never counts as data and gives way when space is short.

A slice plans deltas only where they can beat packs. Maintenance packs related contents together and stores what they repeat
once, so a family that fits one pack (32 MiB of distinct content) and adds little to it, less than 5% of its own size and
less than 16 KiB for each member, is left there:
`pack_held` in the slice report counts such contents. Families that repeat little or outgrow a pack get deltas, and a content
that has a record already goes on as before. `authority optimize` plans every family.

`waiting` counts changes that a record stands in the way of though nothing needs it any more. They are no failure: maintenance
collects the record, and the family is looked at again. After `authority optimize` by hand, run `gc` and repeat it.

Direct-ingest packs are raw by default; adaptive compression is available when
creating or rewriting packs, but current `repack` only rewrites selected
partly-dead packs. It is not a general command for recompressing every healthy
raw pack.

## Tier operations

Inspect configured physical tiers:

```sh
./zeros3 tier status -store /srv/zeros3
```

### Initialize a new or replacement root

If a configured warm/cold mount is intentionally empty:

```sh
./zeros3 tier init -store /srv/zeros3 -tier warm
```

or:

```sh
./zeros3 tier init -store /srv/zeros3 -tier cold
```

Initialization creates the structural tier marker. It does not restore missing
data.

If the failed device held the only copy of a live chunk, verification will
still report that content missing.

### Move and rebalance

`tier move` and `tier rebalance` are dry-run by default. Review their plans
before using `-apply`.

A tier move publishes and verifies the destination copy before removing the
source.

Rebalance derives desired placement from logical roots. If shared chunks have
different tier requirements, the hottest requirement wins.

Volumes and file trees are resolved under the pseudo bucket `~volumes`, with the UUID as the key: the newest generation in
scope `current`, older ones in scope `history`. Without a rule for `history` that applies to them, older generations stay with the
newest. To send what only old generations hold to the cold tier, but keep one tree's at hand, or to send a whole volume away:

```bash
./zeros3 tier policy set -store /srv/zeros3 -scope history -bucket '~volumes' -tier cold
./zeros3 tier policy set -store /srv/zeros3 -scope history -bucket '~volumes' -prefix TREE-UUID -tier hot
./zeros3 tier policy set -store /srv/zeros3 -scope current -bucket '~volumes' -prefix VOLUME-UUID -tier cold
```

It pays where local space is dear. Generations that are kept apart no longer share their coding: on six histories of releases the local
bytes fell to 0.28-0.57, local and remote together rose to 1.27-1.55, and maintenance wrote 1.2-1.6 times as much. It is cheaper from a
remote price per GB of about half of the local one down (`testing-harnesses/deep-frontier/DF200/README.md`).

The maps of all generations follow the rule for `current` and the whole bucket (or the scope), never a rule for one UUID. A
rule that sends `current` and `~volumes` to cold sends the maps to the remote as well; every process start then reads them from there.

Reading an old generation as a whole (export, `tar`, digest, archives) plans its reads ahead and needs few round trips; single
reads from a mount or a block device cost one round trip each until the caches hold them.

Use `-min-misplaced-percent` when you want to avoid rewriting an almost-correct
pack because only a small fraction of its live records are misplaced.

With compression on (the default), a pack that would move whole into the cold
tier, holds no compressed record and looks compressible is recoded there; the dry
run lists it as `recode`. In a store with a remote (`zeros3 remote init`) cold packs
hold restartable LZRC records (DF23), and packs without them are recoded too: about
2 MB/s per core, so a first cold transition of a large store is CPU-bound background
work. Without a remote they are coded like hot packs (DF135), at about 8 MB/s.
When the store has a remote (`zeros3 remote init`), an applied rebalance then
runs the ordinary `remote offload`; it refuses to start, changing nothing, when
the remote credentials are not set. Pass `-offload=false` to keep cold packs
local.

`serve -maintenance-placement` (with `-maintenance gc`, `all` or `optimize`)
does the same work online, without stopping the server: each pass also moves
misplaced sealed packs toward the policy within its pack and rewrite budget
(`-maintenance-max-source-packs`, `-maintenance-max-rewrite-mib`), and, when
the store has a remote and the server has its credentials, then offloads up to
1 GiB of local cold packs, rewrites the live members of remote objects that are
mostly dead (below `-maintenance-max-live-percent`, or by the prices given to
`remote init -cleaning`; see "What remote bytes cost" for when it does not) and,
on the owner of a managed repository only, collects retired objects no backup
root protects after the grace period, at most once per grace period. A stub replaces
a pack only while no read-only process holds the store open; until then the
pass defers. Work left over is reported in the pass's `placement` section and
continued by the next pass. A malformed policy or missing credentials only
disable placement or the remote step, and are reported there.

**Interrupted and repeated transfers.** `remote offload` and `remote recall` can be stopped at any time and run again. An
offload finds the objects that the remote already holds (from the interrupted run, from before a recall, or for a backup),
reads them back whole and does not send them again (`reused_objects`); a large upload goes on where it broke
(`resumed_upload_bytes`; in an unmanaged repository only if the process or the link died, since nothing there collects what
a clean failure would leave). A recall keeps the part that arrived in `tiers/cold/tmp/recall-*.tmp` for the next one;
maintenance removes it after ten minutes. Recalled packs stay local only until the next offload; what
`remote collect` deleted meanwhile has to be sent again. An offload holds up to 64 MiB of upload buffers and, for each of four
objects at once, a stub in `tiers/cold/tmp`.

The remote page cache lives in `remote-cache/` (1 GiB by default;
`ZEROS3_REMOTE_DISK_CACHE_MIB`, 0 turns it off). It is disposable: deleting the
directory while the store is stopped loses nothing. The bound covers the space
its two files occupy (`pages` is sparse: look at `du`, not `ls`). When it is full
it keeps the pages whose loss would cost most requests and bytes, so one long
scan neither displaces what small reads need nor is written in full. Its order
survives a restart. One process writes it; a read-only command beside a server
only reads it. Records that maintenance moves to a new remote object stay
cached, unless the process restarts between the rewrite and the offload. The
first start of this version drops the page files (`*.rpc`) of older ones.

## Replacing a failed tier device

A conservative recovery sequence is:

1. stop the server;
2. attach or mount the intended replacement device;
3. run `tier init` only if that root is genuinely new and empty;
4. run `verify`;
5. repair or restore any missing live chunks;
6. run `verify -deep`;
7. resume service only after the store validates.

The tier marker checks are intentionally fail-closed so an accidentally
unmounted device is not mistaken for an empty tier.

## Corruption recovery

Detect suspected corruption with:

```sh
./zeros3 verify -store /srv/zeros3 -deep
```

`zeros3 repair` can fetch required logical chunks from an explicitly configured
ZeroS3 peer. The local store hashes candidate bytes before publication, so the
peer supplies availability rather than integrity authority.

After repair, run deep verification again. If no peer has the content, restore
it from a verified backup or bundle.

### Pack protection sets

`zeros3 protect` adds Reed-Solomon redundancy for sealed packs, which hold
most payload bytes, and keeps a compressed copy of the files outside packs: journal, snapshots, volume and tree
roots, loose chunks, open segments and the rest ("Files outside packs", below). The copy lies beside the store, or, with
domains, in these ("Rebuilding a store from its domains", below). Offloaded bodies stay uncovered; `protect status`
lists what no pack set covers under `outside_bytes`.

```sh
./zeros3 protect init -store /srv/zeros3                      # parity beside the store
./zeros3 protect init -store /srv/zeros3 -domain /mnt/a/z \
  -domain /mnt/b/z -domain /mnt/c/z -domain /mnt/d/z          # or: over other devices
./zeros3 protect sync -store /srv/zeros3                      # encode what exists now
./zeros3 protect status -store /srv/zeros3
```

`init`, `sync` and `repair` need the server stopped. `status` and `check` do not. A running
server repairs its packs by itself (Online repair, below).

- **Local** (no `-domain`) repairs damaged regions of a pack: unreadable sectors,
  overwritten ranges, up to about 1 MiB in one piece for packs of 1 MiB and more. It
  costs 12.5% of packs of 8 MiB and more, up to 1 MiB for each smaller one, and does
  not survive the loss of the device or of a pack file larger than about 1.5 MiB.
  Maintenance therefore joins packs that rest, as they are, once their separate sets
  have cost as much as the copy (store feature `packjoin1`; older builds refuse the
  store). The promise is per pack: one run of damage is repaired as before, but two
  runs in what used to be two small packs may now fall into one set (`-m 4` covers
  that, and still takes less than separate sets with two columns).
- **Domains** put each column of a pack in a different directory. With `-m` parity
  columns, the packs survive the loss of the whole store's pack files and of any
  `-m` domains. ZeroS3 checks that there are enough domains and that no two share a
  device (`-allow-shared-device` accepts it). It cannot see a shared enclosure,
  host, power supply or account: naming a directory a domain is your statement
  that it fails independently. If some fail together, say so with a name in front,
  `-domain hostA=/mnt/a/z -domain hostA=/mnt/b/z -domain hostB=/mnt/c/z ...`: columns are
  then spread over the groups, `init` refuses a layout that one group could break, and
  `protect status` says how many whole groups may be lost. After groups are declared for an
  existing store, the next sync moves the columns that stand too close
  (`sets_short_of_the_groups`). One domain holds a plain verified copy.

`serve -maintenance` keeps the sets current: after each pass it encodes new packs
(at most 256 MiB a pass) and drops the sets of retired ones. Without it, run
`protect sync` from time to time; packs published since are uncovered. A domain that
is away defers its work and nothing is dropped until it returns. To replace one,
run `protect init` again with the new list and then `protect sync`, which writes only
the missing columns.

```sh
./zeros3 protect check -store /srv/zeros3                     # read packs and sets, change nothing
./zeros3 protect repair -store /srv/zeros3                    # -pack ID for one pack
```

`repair` rebuilds damaged packs and set files, brings back lost packs that hold live
data, and ends with `verify -deep`. A rebuilt pack is published only after it verifies
as the pack its id names. A present pack is repaired where it is: only the slices that
fail their digests are written, after the pack with them in place has verified, so one bad
sector of a 64 MiB pack writes 16 KiB and needs no free space (`written_in_place_bytes`).
A lost pack, a pack longer than it should be, or more than 64 MiB of damage is rebuilt
as a staged copy and renamed (`repairs_staged`). What a set cannot restore is listed and left as it was;
then use `zeros3 repair` with a peer.

A copied or restored store directory may read the sets in domains to repair itself
but refuses to write them. If it replaces the original, run `protect init -adopt`
with the same domains. Managed backups carry the configuration (`PROTECT.json`)
and not the sets.

#### Online repair

`serve` replaces damaged packs with the same bytes while it goes on serving. It needs no flag.

- **Reads** of a damaged or lost pack that has a set are decoded from the set and verified
  until the pack is back. Without a set they fail, as before.
- **Repair** starts when a read or maintenance meets damage. With a set it is written in place
  (see `protect repair` above): readers that hold the file see the repaired bytes, and
  `written_bytes` counts only those. It uses the set, or other copies
  of the damaged records in the store. Without a set, run `zeros3 repair -from PEER` beside
  the server: reads work as soon as its copies arrive, and the pack is restored from them.
  Writing the same content again does the same. A lost file, or a pack with a damaged index,
  comes back only from a set.
- **Check.** With protection sets, every pack and its set are read once in 21 days, and within
  a day after damage was found.

`GET /_zeros3/v1/repair` (signed) reports it; `POST` checks every pack now, or repairs the ones
named in `{"packs":["hot/<id>"]}`. `clean` means that all damage *found* is repaired.
Only `all_checked_since` says that every pack was read. `unavailable` packs have no source
here; `deferred` ones wait for disk space. Both are tried again within the hour.

This is about sealed local packs; the next section is about the other files. It does not make a store highly
available: sets beside the store are lost with its device, and the server is one process.

#### Files outside packs

One bad sector in the journal hides every later commit, and one in `FORMAT.json` keeps the store shut. `protect sync` and
maintenance passes therefore also publish a *metadata generation* of these files, beside the store (in `protect/meta`) or in the domains.
From it a damaged file is mended where it is: only the damaged 64 KiB pieces are replaced, and everything written after
the generation stays.

- **When.** `serve` checks every covered file when it starts and once a day, mends what is damaged, and
  goes on serving; `POST /_zeros3/v1/repair` asks for it now. A store that does not open because of such damage is
  mended by the next `serve` or other owning command, before anything is cut. `protect check` only looks, `protect repair` mends with the server stopped.
- **Nothing is taken back.** A file that passes its own check stays as it is, whatever the generation says, and a damaged one is
  written only if it then passes. Commits, features and snapshots that are newer than the generation are kept.
- **What it cannot mend** it names (`unrepaired`) and leaves alone: damage in what was written after the generation, and damage to a file
  and to the same piece of its copy. Then use `journal salvage`, a backup or a peer, as before.
- **Roots that are gone.** A snapshot, volume or file tree that the generation has and the store has not was deleted since, or lost.
  Nothing tells which, so `protect check` and `protect repair` list it under `roots_deleted_or_lost`. `protect repair -missing` puts
  these back, unless content they need has been collected.
- **A store with a remote.** Damaged or lost stubs and sidecars, `REMOTE.json` and `REMOTE-MANAGED.json` are mended like the
  rest (a lost owner's fence is listed, not put back). The bucket is then asked about the bodies they name: `remote.missing`
  lists objects it says it has not, or has with another size (nothing here brings them back), `remote.unavailable` those it
  did not answer for (wrong credentials, no connection: nothing is concluded). `protect check -remote` and `protect repair
  -remote` ask about every body, with one HEAD per object.
- `PROTECT.json` lost or damaged: beside the store it is mended too. With domains, name them: `protect repair -domain /mnt/a/z ...`,
  then `protect init -adopt`.
- **Cost.** The copy holds the open segment (new small objects not yet in a pack) and the journal, compressed: a few MB, whatever the size of the
  store, more if it keeps loose chunks or large flush logs. It is as old as the last pass.
- Stores that were protected without domains before this feature keep packs only until `protect init` is run again. Then older builds
  refuse to maintain the sets, but still open the store.

#### Rebuilding a store from its domains

With domains, every `protect sync` and every maintenance pass that finds a change also publishes a
*metadata generation* there: the store's other files as they were at one moment, coded or copied
like the packs. If the whole store directory is lost, the domains rebuild it, also with any `-m` of
them missing:

```sh
./zeros3 protect restore -domain /mnt/a/z -domain /mnt/b/z -domain /mnt/d/z /srv/new
./zeros3 protect init -store /srv/new -adopt -domain ...      # make it the sets' writer
```

- **What comes back** is the state of the newest generation: objects, versions, open multipart uploads,
  snapshots, volumes with their flushed edits, file trees, representations, tier placement and
  settings. What was acknowledged after that generation is lost, so the maintenance interval
  bounds the loss. `protect status` shows the generation's time and the journal bytes written since.
- **What does not**: caches, locators and namespace checkpoints (rebuilt), and quarantined
  bytes. They are listed under `left_out`.
- The restore needs no file of the lost store. It writes nothing at the destination unless every part is there and
  the rebuilt store passes `verify -deep`; otherwise it lists what is missing. If the domains serve several stores,
  it lists their sets, and `-set` picks one.
- **No new generation** is published while a domain is away, while packs wait for their sets (a store that
  takes in more than 256 MiB per pass), when the store is damaged, or when it holds an entry this build does not
  know. The report's `metadata.deferred` says which, `protect sync` exits 1, and the previous generation
  stays complete: sets of packs it needs are kept, although the store has dropped them.
- **Stores with a remote** get a generation of their local files too: `REMOTE.json`, `REMOTE-MANAGED.json`, the
  sidecars and the stubs (sparse, as they are). The bodies stay in the bucket: `remote backup create` protects those.
  A rebuilt store reads them from there; its owner's fence names another directory, so `remote collect` stays off
  until `remote manage -takeover` makes it the owner.
- The rebuilt store has the identity of the lost one. Do not run both, and adopt the sets only
  when the old directory is gone for good.
- The domains then hold everything the store holds, `journal/txn.key` included. Protect them like the
  store.
- Domains set up before this feature keep packs only until `protect init` is run again with the same
  domains. After that, older builds refuse to maintain the sets.

`protect check` reads the generation too; `protect repair` writes it anew if files of it are damaged.

To turn protection off, stop the server and remove `PROTECT.json`, `protect/` and
this store's directory under each domain's `zeros3-protect/`. Going back from domains
to local parity, or dropping a domain from the list, leaves its files there too.

### Optional representation roots

Representations are optional acceleration metadata. `verify` always reports a root
that is unreadable, names a different object than its manifest, or depends on
missing components; `verify -deep` additionally reconstructs every live
representation and compares it with the authoritative object. While such a fault
exists the object is still served from its CDC chunks, but `gc -apply` (and the
other destructive passes) refuse to run, exactly as for any untrusted root. Retire
the faulty roots, then continue:

```sh
./zeros3 doctor -store /srv/zeros3 -retire-bad-representations   # exclusive access
./zeros3 gc -store /srv/zeros3 -apply
```

Retiring removes only root files; manifests, CDC chunks and the namespace are
untouched. `gc` also reports and removes orphan roots (their manifest is no longer
live) together with the representation-only chunks they alone kept alive.
`stats -json` reports `representation_*` fields (roots, objects, components,
reachable chunks, root-file bytes, orphan roots).

## Sparse volumes

`zeros3 volume` keeps disk images, database files and other sparse byte arrays
as cheap immutable generations. It works on an offline store (`-store`) or through
a running server (`-endpoint URL`, with the credentials flags of `sync`). Block clients
reach them over NBD, below; there is no mount.

```sh
zeros3 volume import -store ./data disk.raw              # prints the volume's UUID
zeros3 volume write -store ./data -offset 1M -expect 1 UUID < patch.bin
zeros3 volume generations -store ./data UUID
zeros3 volume fork -store ./data -gen 1 UUID             # new volume, shares every block
zeros3 volume export -store ./data -gen 2 -out old.raw UUID   # or -tar FILE|-: one sparse member
zeros3 volume retain -store ./data -keep 7 UUID          # then gc and repack as usual
zeros3 volume import-object -store ./data -bucket b -key disk.raw   # shares the object's chunks
zeros3 volume compact -store ./data -min-live 50 UUID    # drop extents that are mostly overwritten
```

- Every command that changes a volume makes one new generation. `-expect GEN`
  refuses when the head is another one.
- Shrinking discards what lies past the new end; growing again reads zeros.
- **Online.** Programs keep a volume open through the native API
  ([ZEROS3_PROTOCOL.md](./ZEROS3_PROTOCOL.md#volume-endpoints)): one writer per volume and any number
  of readers of its generations. A clean stop of the server publishes every open writer's
  state. After a kill, `volume show` reports flushed edits that no generation holds yet;
  the next writer brings them in, or `volume publish -store DIR UUID` does. Until
  then `read` and `export` show the head without them.
- A server's writer uses up to two layers of 16 MiB in memory, and on disk a flush log of up to 68 MiB and
  a spare of the same size. At most 16 writers are open at once.
- `verify` reports a damaged flush log. The volume's generations stay readable. To give up the flushed
  edits, move the named `.zvl` file out of the store while it is stopped.
- Metadata generations ("Files outside packs") hold flush logs up to the last flush before the generation. In a running server
  they are not checked, because a session uses their files again.
- Deleting generations frees nothing by itself; `gc` and `repack` do.
- An extent of up to 64 KiB stays stored while one of its blocks is still mapped.
  After many small overwrites of data that was written in long runs, `volume compact`
  stores the rests again as a new generation with the same bytes (`unmapped` in
  its output is what the head keeps without reading it). It pays once the older
  generations are deleted, and skips extents that a fork or an object needs
  anyway. Data that was always written in single blocks never needs it.
- `verify` checks every root and map node, `verify -deep` also every block.
- **Backup.** Copies of the closed store directory and managed remote backups
  include `volumes/`. Snapshot bundles and `replicate` do not carry volumes. To
  move one volume, use `volume bundle-export` (with `-base GEN` for only what a
  receiver at that generation lacks) and `volume bundle-import`. Imports keep
  the volume's identity and refuse a replica that has diverged; `-as-new`
  imports a copy as a volume of its own.
- **Tiers.** The newest generation is `current` data to the tier policy. Older ones follow it, unless a rule for `history`
  sends what only they hold to another tier, and with a cold tier to the remote ("Tier operations" below); file trees and all
  that is kept in them (checkpoints, image stores, build caches) likewise. Map nodes stay with the current data: listings,
  marks and `verify` then need no remote.

### Disk images (qcow2, raw)

`zeros3 image` captures disk images state by state, on an offline store (`-store`) or through its server (`-endpoint`). It needs no qemu.

```bash
zeros3 image states -chain vm.qcow2                       # what there is: snapshots by time, then the active state
zeros3 image capture -store ./data -chain vm.qcow2        # one generation per state; prints the volume's UUID
zeros3 image capture -store ./data -volume UUID -chain -consistency filesystem -declared-by fsfreeze vm-monday.qcow2
zeros3 image history -store ./data UUID                   # generations with their notes
zeros3 image restore -store ./data -state before-upgrade -out disk.raw UUID
zeros3 image restore -store ./data -format qcow2 -gen 7 -base 6 -backing disk6.qcow2 -out delta.qcow2 UUID
zeros3 image capture -store ./data -volume UUID -original vm.qcow2 && zeros3 image restore -store ./data -original -out vm.qcow2.copy UUID
```

- **What is read again.** A capture starts from the newest generation whose state the image still has, and reads what the
  image's tables cannot prove unchanged. That works for internal snapshots, and for backing files that were not touched since.
  The *active* state of a file that is still written is no such base: take a snapshot, or put an overlay on top, and capture that.
- **What is trusted.** That the image was written by programs that keep the format's rules, and that a file with the
  same size, time and tables is the same file. `-verify` and `image verify UUID FILE` compare every byte.
- **Consistency is declared, never derived.** `-consistency [SNAPSHOT=]crash|filesystem|application` records what the one who froze the
  guest knows; without it the note says `unspecified`. A snapshot of a running guest is at best crash-consistent. The memory state of a
  snapshot is reported in the note and not captured; only `-original` has it.
- **Images in use** are refused: qemu's own locks are respected and held, and a file that changes while it is read ends
  the capture. With overlays, capture the layer below the one in use.
- **`-original`** keeps the file itself, byte for byte, in a volume of its own that survives without the states. Beside the states it costs
  little if its clusters are plain or compressed by qemu's zlib. Other compressors (zlib-ng, zstd) are kept as they are, which costs their full size.
  A capture and a restore then compress every such cluster again, about 30 MB of content per second and core.
- **A capture that failed** leaves what it had published. Through a server the head may then be a generation without a note:
  that is no state, `restore` does not take it, and the next capture completes it.
- **A delta** (`-base`) contains only what changed and is a qcow2 file over `-backing`, which is compared with
  the base generation first unless `-trust-backing` is given. A wrong backing file makes a corrupt disk.
- **Not supported:** encryption, external data files, extended L2 entries, VHD, VHDX, VMDK, and images on devices. Backing files are followed only
  with `-chain`: an image from somebody else can name any file of this machine.

### A raw disk that follows a volume

`zeros3 volume checkout` makes an ordinary file hold a generation, and later another one, with work for what differs:

```bash
zeros3 volume checkout -endpoint "$URL" -gen 6 -out /vm/disk.raw UUID     # no file yet: a new sparse one
zeros3 volume checkout -endpoint "$URL" -out /vm/disk.raw UUID            # to the head; back to -gen 6, or to a fork, the same way
zeros3 volume checkout -endpoint "$URL" -overwrite -out /vm/disk.raw UUID # whatever the file holds: compare it, replace what differs
zeros3 volume changes -endpoint "$URL" -from 6 -exact UUID                # what differs, one range per line; also -from OTHER-UUID@3
```

- **What the base is.** `.disk.raw.zeros3` beside the file says which generation it holds and how the file looked then (inode, size, times). As long as that
  is so, only the maps of the two generations are compared, and neither the rest of the file nor the rest of the volume is read. If the source has deleted the old
  generation, or only the file's owner or mode changed, the file is read and compared with digests.
- **What is refused.** A file without that receipt, one that was written since (a guest's writes would be lost), another volume's that is no fork, and a file that
  is open for writing by qemu's locks or being checked out. `-overwrite` accepts the first three. The file must not be in use: a program that has it open sees both generations mixed.
- **What is proven.** Every map node and chunk by its SHA-256, from the generation's commitment down. The receipt trusts the file's times; `-check` reads the file instead.
- **Interruptions.** New content is collected in `.disk.raw.zeros3-new` first. Until it is complete the disk is untouched, and the next run, for any generation,
  uses what is there. After that point the next run finishes the change without the source, then compares the whole file. This needs room for the changed chunks for a while and writes them twice.
- **When it does not pay.** Comparing without a base fetches each chunk of which only a part is still mapped, since only whole chunks can be checked by digest. After many small
  overwrites that can be more than the volume's data; `volume compact` helps, and so does keeping the generation that consumers hold, for example by a view of `volume:UUID@6`.
  A small disk on a fast link is copied whole (`volume export`) about as fast.
- Holes and zeros become holes. Files only, no devices. Not below an owner's path.

**Programs for incremental backups** can ask over NBD (next section) for the blocks that changed since a generation: the export `UUID@7` has a metadata context
`qemu:dirty-bitmap:6`, and `qemu:dirty-bitmap:OTHER-UUID@3` for a fork. `nbdinfo --map=qemu:dirty-bitmap:6 URI` prints it.

**Ceph RBD.** `volume export-diff` writes the format of `rbd export-diff`, `volume import-diff` reads it (versions 1 and 2):

```bash
rbd export-diff pool/disk@mon - | zeros3 volume import-diff -store ./data -                       # a new volume; prints its UUID
rbd export-diff --from-snap mon pool/disk@tue - | zeros3 volume import-diff -store ./data -volume UUID -   # its next generation
zeros3 volume export-diff -from 6 -gen 7 -out step.diff UUID                                      # snapshots are named UUID.6 and UUID.7
```

A stream is applied only to a head that has the snapshot name it starts from, and one that ends early changes nothing. The name is all that the format has to identify a base: that
two disks with one name are equal is the sender's word. `import-diff` works on an offline store.

**Forks are not merged.** Two guests that wrote to forks of one disk have two file systems. Blocks that both left alone or only one changed can be told apart
(`changes`), but a disk with both sets of changes is damaged. Merge files instead.

### Volumes as disks (NBD)

A server can offer its volumes to any client of the Network Block Device protocol: qemu,
`nbdcopy` and `nbdinfo` (libnbd), fio, or a kernel's `nbd-client`. Nothing needs root here.

```sh
zeros3 serve -store ./data -nbd /run/me/z.sock -nbd-write        # without -nbd-write all exports are read-only
nbdinfo --list 'nbd+unix:///?socket=/run/me/z.sock'
nbdcopy --flush disk.raw 'nbd+unix:///UUID?socket=/run/me/z.sock'
qemu-system-x86_64 -drive 'file=nbd+unix:///UUID?socket=/run/me/z.sock,format=raw,discard=unmap' ...
zeros3 volume publish -endpoint http://127.0.0.1:9000 UUID       # a snapshot while the disk is in use: generation 7
qemu-img convert -O qcow2 'nbd+unix:///UUID@7?socket=/run/me/z.sock' backup.qcow2
zeros3 nbd -endpoint https://store:9000 -listen /run/me/r.sock -write UUID     # on another machine
```

- **Names.** `UUID` is the volume, writable where writing was allowed. `UUID@7` is generation 7 and
  `UUID@head` the newest one when the client attaches, both read-only. Use a number for long
  copies: a client that connects again to `@head` may find a newer one.
- **One writer.** All connections to `UUID` share the volume's one writer; `volume write` and other
  native writers get `VolumeBusy` meanwhile, and the volume is refused to NBD clients while they
  have it. When the last connection ends, the state is published as one generation if anything was written.
- **Durability** is that of a disk with a volatile cache. A write is safe after the client's
  flush or with FUA. After a crash of the server unflushed writes may be gone, although they were
  acknowledged; a client that connects again by itself, as with qemu's `reconnect-delay`,
  would not notice, so restart it instead. A clean stop of the server loses nothing.
- **Snapshots** taken in use are crash-consistent: what a disk holds after a power cut. Flush or
  freeze in the client first if that is not enough.
- **Access.** NBD has no authentication, so there is only a unix socket that its owner can open (mode
  0600). To reach a store from elsewhere use `zeros3 nbd` there, which signs its requests, or
  forward the socket with `ssh -L`. `zeros3 nbd` serves the named volumes only. If the server does
  not answer an edit, the disk reports errors until its clients have disconnected.
- **Space.** Trim frees whole blocks; `gc` and `repack` return the space once old generations are
  gone. A write to an allocated block needs new space too, so a full disk (`ENOSPC`) can happen anywhere.
- **Cost.** Beside the server it is far cheaper than the HTTP API for small requests; `zeros3 nbd`
  costs what that API costs. A connection holds up to 8 MiB of requests; at most 64 connections are served.
- **Not offered:** TLS, TCP, resizing while attached, `CACHE`. The process umask does not matter, but the socket's
  directory should be the owner's: whoever may write there can put another socket in its place.

## File trees

`zeros3 tree` keeps directories of files as a native, writable tree with
immutable generations: source trees, configuration, build outputs, backups of
a directory. The commands work on an offline store, or on a running server (`-endpoint`, below); `zeros3 mount` shows
a tree as a file system.

```sh
zeros3 tree import -store ./data ./project               # prints the tree's ID
zeros3 tree sync -store ./data ./project TREE            # a later state as the next generation
zeros3 tree ls -store ./data TREE src
zeros3 tree cat -store ./data -gen 1 TREE src/main.go
zeros3 tree write -store ./data -expect 2 TREE notes.txt < notes.txt
zeros3 tree mv -store ./data TREE src lib                # one row, whatever is below
zeros3 tree batch -store ./data TREE < changes.jsonl     # many changes, one generation, all or none
zeros3 tree export -store ./data -gen 1 -out ./old TREE
zeros3 tree retain -store ./data -keep 30 TREE           # then gc and repack as usual
```

- Every command that changes a tree makes one new generation or changes
  nothing. `-expect GEN` refuses when the head is another one.
- `sync` reads a file only if its size or modification time changed
  (`-checksum` reads all). `-skip-special` leaves devices, sockets and FIFOs out. If a file changes while it is read, its path is listed
  under `changing`, and the next sync reads it again.
- Kept: names as raw bytes, regular files with holes, directories, symbolic
  and hard links, the twelve permission bits, owner and group numbers,
  modification times, devices, FIFOs, sockets, and extended attributes with the ACLs and file capabilities among them
  (`-no-xattrs` leaves those as they were; `tree xattrs` shows them). Not kept: access and change
  times, and that a symbolic link or special file has several names. All of it is recorded, never enforced.
- `export` sets modes, times, user attributes and ACLs. Owners, devices, capabilities and other attributes that take a privilege come only
  with `-owners`; `left_out` counts what an export did not make. A tar stream has everything but sockets.
- The first special file or extended attribute in any tree makes older builds refuse the store.
- `batch` takes one JSON object per line: `op` is `mkdir`, `write`, `append`,
  `truncate`, `punch`, `rename`, `remove`, `link`, `symlink`, `clone`, `compose`, `put`, `mknod`, `setxattr`, `removexattr` or
  `setattr` ([all fields](./ZEROS3_PROTOCOL.md#tree-endpoints)), with `path`, and `to`, `target`, `offset`, `length`, `size`, `text`,
  `data` (base64), `file`, `ranges`, `from`, `all`, `mode`, `mtime`, `uid`, `gid` as needed.
- Files are not objects. An S3 request never sees a tree, and a write to an
  object, a volume or another tree never changes a file. Equal bytes are still
  stored once.
- Deleting files or generations frees nothing by itself; `gc` and `repack` do.
  Deleted data of up to 16 MiB per tree may stay until later commits.
- `verify` checks every root and map node, `verify -deep` also every chunk;
  `tree check` also proves names, link counts and extents of one generation.
- **Backup.** Copies of the closed store directory, managed remote backups and
  `handoff` include `filetrees/`. Snapshots, snapshot bundles, `replicate`,
  `sync` and `fork` act on object namespaces and do not carry trees. To move one
  tree use `transfer` between running servers, or `tree bundle-export` (with `-base GEN`) and `tree bundle-import`,
  which follow the rules of volume bundles.

### Working on a branch of a tree

```sh
FORK=$(zeros3 tree fork -store ./data TREE | jq -r .tree)                      # a branch; takes milliseconds
zeros3 tree export -store ./data -track work.track -out ./work "$FORK"          # a directory to work in; the track file stays outside of it
...                                                                            # edit, rename, build, with any program
zeros3 tree sync -store ./data -track work.track ./work "$FORK"                 # as the branch's next generation
zeros3 tree diff -store ./data -common TREE "$FORK"                             # what the branch did
zeros3 tree merge -store ./data -plan TREE "$FORK"                              # what would happen, conflicts by path
zeros3 tree merge -store ./data -resolve etc/app.conf=theirs TREE "$FORK"       # and do it
```

- All of it works with `-endpoint`, too, and without a mount. Of course a branch can also be mounted (`mount -rw tree:$FORK`) or edited by commands.
- The tree goes on meanwhile. To bring its state into the branch, merge the other way round, `tree merge "$FORK" TREE`, settle conflicts there, and check the result; the way back is then a fast-forward. Branch and tree
  can be merged as often as you like, in both directions.
- With conflicts nothing changes and the command fails, after listing them. `-resolve PATH=ours|theirs`, once for each, or `-prefer ours|theirs` for all others say whose changes count: *ours* is the
  tree that is changed. For a content that is neither, take one and write the file afterwards in the branch.
- `-track FILE` makes a sync follow renames of files and directories in the working copy, by the numbers that the host's file system gives them. Without it a renamed file is a removed and a new one, and
  a change of it in the tree is a conflict. A sync with it is refused if the branch has another generation than the directory has seen: make a new export, or say `-expect`. On hosts that do not say when a file was made it follows none.
- **The common generation is kept.** `tree retain -keep N` and `sync -keep N` leave out the newest generation that a tree and a branch of it both go back to, for as long as both are there,
  so a merge stays possible (DF238). After a merge or a sync the hold moves to the new common generation and the old one goes with the next retention. The first generation of the branch does for
  the one it was forked from where that is gone. Deleting a generation by its number still works and still breaks the merge.
- To undo a merge use `tree revert`. The branch counts as merged all the same: merging it again brings only what is new in it since.
- Forks made by builds before DF208 can be merged once. The first merge marks the store with `treemerge`, which older builds refuse.
- **A branch of another copy of the tree.** A tree that a store got by `transfer`, `bundle-import` or a workspace import goes on there under the same ID. A branch made from such a copy, beyond the generation that
  this store has, is not believed to contain this store's newer generations: before DF239 a merge took it as a fast-forward and lost what only this store had. It is refused without `-base`; with `-base TREE@N`,
  a generation that both copies had, it is merged, and files that both copies made since are two files, whatever their numbers. Such a merge can be done once; go on from the result.
- With several trees that belong together, or an object that names the state, put `"merge": {}` beside `from` in a transaction ([protocol](./ZEROS3_PROTOCOL.md#merging-branches-of-a-tree)).

### Trees on a running server

```sh
zeros3 tree import -endpoint "$URL" ./project                    # a new tree; prints its ID
zeros3 tree sync -endpoint "$URL" -keep 30 ./project TREE        # the next generation, and only the newest 30 stay
zeros3 tree sync -endpoint "$URL" /etc TREE hosts/alpha/etc      # one directory of a tree that several hosts share
echo ok | zeros3 tree write -endpoint "$URL" TREE status         # every editing command and `batch` work, too
zeros3 tree export -endpoint "$URL" -gen 7 -out ./old TREE
zeros3 tree export -endpoint "$URL" -update -delete -out ./project TREE   # change ./project to the head; only what differs is fetched
```

- Every command but `digest` and the import of a bundle works with `-endpoint`; `bundle import -endpoint` takes a bundle. Nothing has to stop: reads, uploads and maintenance go on.
- **One command, one generation, or nothing.** A client that dies or loses its connection leaves the tree as it was. What it had sent stays until
  the next `gc`, and is not sent again if the command is repeated before.
- **Several clients** may change one tree at once: their commands follow each other. Syncs that meet begin again from the new head, up to five times, without
  reading a file twice. `-expect GEN` refuses instead.
- `sync` compares sizes and times with a copy of the tree's map. It keeps that copy below the user's cache directory (`-map-cache DIR`; empty: no copy), so later
  syncs fetch only what changed in it. The copy has the contents of files up to 2 KiB, so only its owner may read it. It may be deleted at any time.
- Content is sent once and only if the server lacks it. `-wire-link-mbit N` compresses what is sent, for links below 200 Mbit/s.
- One generation takes about a million changed files; sync a larger directory in parts, with PATH.
- A tree that is mounted for writing is refused as busy. Below an owner's address these commands are not served.

## Mounting trees and snapshots

On Linux (4.20 or later, with FUSE) a file tree or a snapshot can be used as
an ordinary directory, by any program and without copying it first.

```sh
zeros3 mount -store ./data tree:TREE /mnt/t              # the last generation, read-only
zeros3 mount -store ./data tree:TREE@7 /mnt/t            # generation 7
zeros3 mount -store ./data -rw tree:TREE /mnt/t          # for changing it
zeros3 mount -store ./data snapshot:ID/photos/ /mnt/s    # the objects below a prefix
zeros3 serve -store ./data -mount /mnt/t=tree:TREE -mount-rw /mnt/w=tree:OTHER
umount /mnt/t                                            # the command then ends; or send it SIGTERM
```

- `mount` runs in the foreground until the directory is unmounted. A read-only
  one can run beside a server on the same store, but that server deletes no
  files meanwhile. For long mounts, and to write while serving, use `serve
  -mount` and `-mount-rw`: maintenance goes on under them.
- A mounted generation or snapshot is pinned: it does not change, and deleting
  it is refused. Every byte is checked against its digest when it is read; damage
  gives an I/O error.
- **Durability of `-rw`.** Changes are visible at once. `fsync` or `fdatasync`
  of any file or directory commits everything done so far. Otherwise a commit
  comes every 5 seconds (`-commit`) and at the end. `sync` and `syncfs` alone
  do not commit, because Linux does not pass them on. A crash leaves the last
  commit, whole. `umount` returns before the last commit is done; wait for the
  command to end before you use the store.
- Each commit is a generation. Those a mount made on the way are removed when a
  later one replaces them; `-history` keeps them. The generation a mount began with, and those a capture names, stay. After a crash some may be left:
  `tree retain`.
- `cp` within one mount shares the chunks and copies no data.
- Modes and owners are enforced as in any file system, for the owners the tree
  records. A tree made before DF161 with `tree create`, `mkdir` or `write` by a user
  other than root records owner 0; `tree setattr -uid N TREE PATH` changes that. Only the user who mounted may enter; `-allow-other` lets others in.
  Set-id bits have no effect.
- Extended attributes are shown and taken where the tree has some, or with `-rw -xattrs`; each write then costs the kernel a further
  question. FIFOs, sockets and devices are shown and can be made; devices have no effect. ACLs are not shown, because a mount does not enforce them.
- Not supported: ACLs, preallocation, `O_TMPFILE`, renames that exchange. Access times are not kept.
  The change time is the modification time once the kernel has dropped its own.
  `du` counts holes as if they were stored. Locks hold on one machine, which is also
  the only one that can use a tree for writing.
- A snapshot shows what `snapshot export` would write, and refuses keys that
  cannot be files unless `-catalog` is set.
- Without root the system's `fusermount3` makes the mount; `-allow-other` then
  needs `user_allow_other` in `/etc/fuse.conf`.
- Creating many small files takes about 0.3 ms each, and an `fsync` about 1 ms
  more than on ext4. Load large directories with `tree import` or `tree sync`.

## Model checkpoints

`zeros3 checkpoint` keeps a checkpoint of many files as one generation of a file tree
and stores it as references where an earlier one has the same tensors, even if the
files, their order or the number of ranks differ.

```sh
zeros3 checkpoint save -store ./data ./ckpt/step-1000            # prints the tree's ID
zeros3 checkpoint save -store ./data ./ckpt/step-2000 TREE       # the next generation, looked up in the head
zeros3 checkpoint save -store ./data -like TREE@2 ./export-hf    # another tree that shares its tensors
zeros3 checkpoint status -store ./data TREE                      # formats, tensors, what is missing
zeros3 checkpoint tensors -store ./data TREE
zeros3 checkpoint cat -store ./data -slice 0:10,: TREE model.embed_tokens.weight > rows.bin
zeros3 checkpoint extract -store ./data -match '^model\.' -out model.safetensors TREE
zeros3 checkpoint restore -store ./data -gen 1 -out ./step-1000 TREE
```

- **Files are kept exactly**, including headers, padding and files it does not
  understand; `restore` gives them back byte for byte. `cat` and `extract` are derived:
  they put a tensor together from its parts, whatever layout it was saved in.
- **All or nothing.** The generation appears when every file is stored. A group that lacks a file
  its index, `.metadata` or numbered names call for, or has a file cut short, is refused;
  `-partial` stores it, and `status` and `restore` go on saying so. A directory that
  changes while it is read is refused too. Not noticed: a missing rank when
  no file tells how many there are (one Safetensors file per rank without an index).
- **What is found again:** tensors equal in value and type, whole or split along any one axis, or two on a mesh.
  Values that changed are stored as in any tree, so
  consecutive training steps usually share nothing. Transposed, fused or converted tensors do not match.
- Understood: Safetensors, PyTorch distributed checkpoints, zip files of `torch.save`.
  Nothing in a pickle is executed. Loading a restored file with a program that does is at your own risk, as ever.
- Save a directory with several copies of one state (a distributed checkpoint and an exported model) as
  one group: the later copy refers to the earlier one.
- Generations are listed, deleted, bundled and archived with `zeros3 tree` and `zeros3 archive`, and moved between servers with `zeros3 transfer`. A
  `tree bundle-export -base GEN` of a new layout holds little more than its headers.

### Checkpoints on a running server

`status`, `tensors`, `cat`, `extract` and `restore` also take `-endpoint URL` instead of `-store`. What a job reads there is one of two
things, and they are not mixed:

- **The files themselves**, under S3 names: `s3://tree-TREE-GEN/PATH`, or `s3://tree-TREE/PATH` for the head. Readers that know
  S3 need nothing else, such as PyTorch's `S3StorageReader` and `FsspecReader`, or the Run:ai model streamer. Any file tree can be read so. Name the
  generation in a job: the head may move between two requests. The names are read-only and not in the list of buckets.
- **Tensors by coordinates**, a new Safetensors file made for the request out of any layout. A rank gets its part and nothing else:

```sh
zeros3 checkpoint cat -endpoint "$URL" -slice :,512:1024 TREE model.layers.0.mlp.down_proj.weight > part.bin
zeros3 checkpoint extract -endpoint "$URL" -boxes rank3.json -out rank3.safetensors TREE
```

`restore` reads and writes only what differs, if it knows where to look:

```sh
zeros3 checkpoint restore -endpoint "$URL" -gen 7 -update -out ./ckpt TREE          # ./ckpt becomes generation 7
zeros3 checkpoint restore -endpoint "$URL" -have ./old -out ./new TREE              # ./old stays as it is
zeros3 checkpoint restore -endpoint "$URL" -have ./run1=TREE1@9 -out ./new TREE     # say what ./run1 is, if it was not made by restore
zeros3 checkpoint restore -endpoint "$URL" -files '^rank_0[0-3]' -out ./mine TREE   # one host's files
```

- Every byte taken from the host has been compared with a digest of the generation's map. A rank that is missing or damaged is replaced, the others
  stay; a layout with other ranks is put together from the ranks that are there.
- `-update` publishes the directory at once and needs space only for files that change. Those that do not are
  hard links until the old directory is gone. Files the generation lacks make it refuse, unless `-delete` is given. Nothing else should
  write to the directory meanwhile. Without `-update` the output must not exist.
- An interrupted restore leaves `.zeros3-restore-NAME-NUMBER` beside the output. The next one for the same output uses and removes it; it may be deleted.
- A restored directory has the attribute `user.zeros3.generation`, which tells the next restore where to look. It is a hint; without it, name the
  generation with `-have DIR=TREE@GEN`, or only equal files and equal chunks are found.
- With `-files`, parts of interleaved matrices may come as ranges of the files, since whole chunks would be many times larger. No digest
  covers those (`unproven_bytes`); they are as good as any download from this server. A complete restore has none.
- Chunks are fetched whole, so some 100 KB per tensor come along at the ends of tensors, even if nothing changed.
- `-have`, `-update` and `-files` work with `-store` too.

### Many consumers of one checkpoint

A job that loads a checkpoint is many readers: the ranks of a new topology, replicas that want the same shards, the stages of a
pipeline. Asked for by each, every stored byte that several of them need is read and proved once per reader. A **group** asks for
all of them at once; each stored byte is read once for all, and each consumer still gets exactly the file its boxes give alone.

```sh
zeros3 checkpoint group -endpoint "$URL" -group ranks.json TREE                  # makes the group, prints its ID and plan
zeros3 checkpoint fetch -endpoint "$URL" -group ID -consumer rank3 -out rank3.safetensors   # on each host, by each rank
zeros3 checkpoint group -endpoint "$URL" -group ranks.json -out ./mine TREE      # or all on one host: ./mine/NAME.safetensors
zeros3 checkpoint group -store ./data -group ranks.json -out ./mine TREE         # offline, in one pass
```

`ranks.json` lists the consumers, `[{"name": "rank0", "tensors": [boxes as for extract]}, ...]`, or
`{"consumers": [...], "buffer_mib": 128, "wait_seconds": 30}`. A consumer may have `"priority"`: lower numbers are served first.

- **What is shared** is reading and proving: ranks that cut a matrix otherwise than it was stored, replicas, and ranks whose files
  weave the same stored chunks (a layout saved after another). Each consumer is still sent its own bytes.
- **Memory** is the group's buffer (default 128 MiB, at most 1 GiB for all groups of a server), not a cache: what the last consumer
  that needs it has copied is gone. A consumer that falls behind keeps what it still needs until the buffer is full; then it reads
  that again by itself, and nobody else waits for it.
- A consumer that is interrupted goes on with a range (`fetch` does that by itself). One that goes away, or does not come within the
  wait, gives up its share. The group ends when nobody has read from it for the wait, or with `DELETE`. It holds its generation
  meanwhile: that generation cannot be deleted, and `tree retain` keeps it. A server that restarts has no groups.
- PyTorch's DCP plans all ranks on one coordinator: a StorageReader can make the group in `prepare_global_plan`, and each rank reads
  its own file (testing-harnesses/deep-frontier/DF216/code/dcp_job.py).

## Composing objects and moving generations online

`zeros3 compose` makes one object out of parts of what a running server holds, without downloading them:

```sh
zeros3 compose s3://logs/a s3://logs/b s3://logs/day                 # parts of any size, joined
zeros3 compose 's3://b/big#0+1048576' s3://b/patch 's3://b/big#1048576-' s3://b/big2   # an insertion
zeros3 compose volume:UUID@3 s3://images/disk.raw
zeros3 compose -tar tree:UUID@2/src s3://releases/src.tar            # or snapshot:ID/PREFIX
zeros3 compose -recipe request.json s3://b/shard.tar                 # literal bytes, conditions: ZEROS3_PROTOCOL.md
```

It also writes into file trees and volumes, as one new generation:

```sh
zeros3 compose s3://b/release-7/ tree:new                             # all objects below a prefix as a new tree
zeros3 compose -replace snapshot:ID/site/ tree:UUID/www               # a directory in the place of what is there
zeros3 compose tree:UUID@3/etc/app.conf tree:UUID/etc/app.conf        # a file back from an older generation
zeros3 compose -expect 12 s3://b/head volume:OTHER#0+4096 tree:UUID/f # ranges, if the head is generation 12
zeros3 compose s3://images/disk.raw volume:new                        # or volume:UUID#OFFSET, into one that is there
```

Trees and volumes name the chunks that they take and copy little: a prefix of 7000 objects becomes a tree in 0.1 s, and nothing passes through the client. They keep these
chunks, also when all sources are deleted. A range that takes a part of a chunk keeps all of it. `zeros3 tree batch` has the operation `compose` for many paths in one generation.

An object made this way is an ordinary one with its own history, and depends on none of its sources. What it stores is what is new to the store in content-defined chunks. Parts
of large objects and tree files are shared; small objects inside a tar and volumes (which keep 4 KiB blocks) are
mostly stored again until maintenance packs them together.

### Patches: the difference as a file

`zeros3 patch` writes the difference between two contents into a file, and applies it wherever the first one is, whatever holds it there:

```sh
zeros3 patch create -endpoint "$A" -base volume:UUID@6 -out p.vcdiff volume:UUID@7      # what changed between two generations
zeros3 patch apply  -endpoint "$B" -base s3://images/disk-6 p.vcdiff s3://images/disk-7  # another server has the old one as an object
zeros3 patch apply  -endpoint "$B" -base tree:ID/disk.img p.vcdiff tree:ID/disk.img       # or as a file, which becomes the new one
zeros3 patch apply  -base disk-6.raw p.vcdiff disk-7.raw                                 # or as a file on this computer
xdelta3 -d -s disk-6.raw p.vcdiff disk-7.raw                                             # and without zeros3
zeros3 patch create -base old.db -out p.vcdiff new.db                                    # of two local files, to send to a server
zeros3 patch create -endpoint "$A" -out all.vcdiff s3://b/key                            # no base: the whole content
```

- **Either side** is a version of an object, an entry of a snapshot, a generation of a volume or a file of a tree. A patch holds sizes, the SHA-256 of the result and of an object that is the base,
  and an object's content type and metadata or a file's mode and time (`patch show`); no names or IDs, and nothing that it needs besides the base.
- **Safe:** the result is published only if its SHA-256 is right, as one new version or generation. A patch for another base changes nothing. Bases that are volumes or tree
  files are not hashed first, so a wrong one is noticed at the end.
- **Cheap to make:** the server compares the lists of chunks and reads what differs. For volumes and tree files it also reads the new content once, for its SHA-256: about a second for
  each GB, holes included. Applying reads the result once too.
- **In place:** if the base is the head of the volume or file that is written, only what changes is written, and the size follows. Elsewhere, chunks of the base are named, not copied. The result is all of the volume: edits that were flushed after the base's
  generation, and not published yet, are replaced as by any whole write.
- **Format:** VCDIFF (RFC 3284) with xdelta3's extensions: an application header, checksums, `lzma`. `-plain` leaves these out, for open-vcdiff and other readers; give such a patch's `-sha256` when you apply it.
  Patches that `xdelta3 -e` wrote apply too, except those with `-S djw` or `-S fgk`.
- **Which way to take:** `transfer`, bundles and archives keep IDs, generations and versions, and need the same root on both sides. A patch keeps the bytes only and needs just these. Where `xdelta3` is used today, patches are
  of a similar size (0.8 to 1.3 times; a few hundred bytes more for tiny ones), and neither side downloads anything.
- Limits: a patch is read from its file as it is sent (from standard input it goes to a temporary file first), so the client needs a few MB whatever its length; the server keeps it in its `tmp` directory
  while it works and takes as much as its free space allows (`patch_max_bytes` in discovery; servers before DF240 take 1 GiB). One content each: for directories use `tree sync` or `compose`.

### Changing many objects at once

`zeros3 rename` and `zeros3 transaction` change objects of a running server all or none, in one durable step (protocol: "Transactions"). Nothing is copied, and no reader sees a part of it:

```sh
zeros3 rename -endpoint "$URL" s3://b/runs/tmp-42/ s3://b/runs/2026-12-25/            # all objects below; refused if something is there
zeros3 rename -endpoint "$URL" -replace s3://b/site/staging/ s3://b/site/current/     # staging takes the place of all of current
zeros3 transaction -endpoint "$URL" -dry-run change.json                              # check conditions, count what would change
zeros3 transaction -endpoint "$URL" change.json
```

- A command retries a lost reply by itself. Run it again with the same `-operation-id` if it was killed: what was applied is found, not repeated.
- What was replaced or moved away stays as retained versions of the old names until `prune`, and takes their journal rows, no content.
- The first transaction marks the store with the feature `objecttxn`: builds before DF188 then refuse it. `zeros3 journal unseal` (offline) writes a journal
  of single changes, with the same state and versions, and takes the mark away.
- Moving 100,000 objects takes a little under a second, in which other writes wait. Divide very large moves if that is too long.

A transaction can also publish the next generations of file trees and volumes, so that a pointer and what it names, or a disk image and its description, change at one instant
(protocol: "Generations of trees and volumes in a transaction"). Prepare them where nobody looks:

```sh
zeros3 tree fork -endpoint "$URL" "$TREE"                   # prints the fork, with its ID
zeros3 tree sync -endpoint "$URL" ./release-8 "$FORK"        # any changes, as often as needed; then check it
zeros3 transaction -endpoint "$URL" change.json
zeros3 tree delete -endpoint "$URL" "$FORK"
```

with this `change.json`, if the live tree is at generation 7 and the fork at 2:

```json
{"roots": [{"tree": "<UUID of the live tree>", "expect": 7, "from": {"id": "<UUID of the fork>", "generation": 2}}],
 "do": [{"put": "s3://b/current.json", "text": "{\"release\": \"r8\", \"generation\": 8}"}]}
```

- If the live tree or volume is not at `expect` any more, nothing changes. Look at what was published meanwhile, and prepare again from there.
- To go back, publish an older generation of the same tree or volume with `from`; it becomes the newest one. `zeros3 tree revert -gen N TREE` and `zeros3 volume revert -gen N VOLUME` do that for one,
  `zeros3 capture revert` for a whole application (below).
- If the server says that the store must be reopened, a disk error left the outcome open: the participants take no further changes, and the next start completes the transaction or drops it.
- The first such transaction marks the store with `roottxn`: builds before DF204 then refuse it, until `zeros3 journal unseal`.

### Preparing a change before it is decided

A *stage* holds a change of many objects, or of one tree or volume, beside what is there, durable and invisible under the served names, until it is committed at once or discarded:

```sh
ID=$(zeros3 stage create -endpoint "$URL" -note "release 7" s3://app/site)     # what it may change; notes what is there now
zeros3 stage put -endpoint "$URL" -mirror "$ID" ./build s3://app/site          # after a crash or a lost connection: the same command again
zeros3 stage import -endpoint "$URL" "$ID" s3://app/site/data dump.tar         # or a snapshot out of an archive or bundle
aws s3 cp big.bin "s3://stage-$ID/app/site/big.bin"                            # or any S3 client: stage-ID, then BUCKET/KEY
zeros3 stage delete -endpoint "$URL" "$ID" s3://app/site/old.html
zeros3 stage show -endpoint "$URL" "$ID"                                       # counts; `changes` lists every row; `list` all stages
zeros3 stage check -endpoint "$URL" "$ID"                                      # reads and hashes all of it; exit 3 if a commit would be refused
zeros3 stage commit -endpoint "$URL" -prepared DIGEST "$ID"                    # exactly what check saw, all or nothing
zeros3 stage discard -endpoint "$URL" "$ID"                                    # or give it all back
```

- **Conflicts.** The commit is refused, and changes nothing, if a name that it would change is not what it was at `create`. With `-mirror` the whole scope must be as it was. Of two stages made
  against one state the first commit wins. `rebase` takes the present state for the new base; a mirror must then be put again, since it was compared with the old one.
- **What `put` sends.** Files that the base or the stage has with the same size and MD5 are not sent; of others only the chunks that the server lacks. Without `-mirror`, equal files are staged by reference.
- **Trees and volumes.** `stage tree ID TREE` and `stage volume ID VOLUME` print the ID of a fork. Change it like any other (`zeros3 tree`, `zeros3 volume`, `zeros3 image capture -volume`), then commit: it
  becomes the next generation of the target if the target's head is still the one that was forked. One commit takes objects and up to 32 trees and volumes, all at one moment. A target that is mounted or open is refused.
- **Space.** A stage is a bucket `stage-ID` and one snapshot for each scope, both in the usual lists; its objects count in the budget of the names they are for. Old and new content are there together until the
  commit, and then until the next prune and collection. Discarded content goes with the next collection.
- **Expiry.** A server discards a stage 7 days after `create` or the last `extend` (`-ttl`). A committed one keeps its record for a day, so that a repeated `commit` gets the first answer.
  A bucket `stage-ID` that has no record after an hour is what is left of a cut operation, and goes: do not delete `.stage/record.json`.
- **Format.** The first stage marks the store as the first transaction does (`objecttxn`). A build that knows transactions and not stages serves the store, shows the bucket, and leaves the stage as it is.
- **Limits.** About 500,000 staged objects for one commit. Names up to 1024 bytes less the bucket's name (12 bytes more for deletions). Buckets with S3 versioning are refused, since transactions are. Not served
  below an owner's path. A limit on retained bytes needs room for the staged bytes once more while the commit runs.

### Tables

A table is a set of immutable Parquet files with snapshots, columns that keep their identity, and partitions. It is stored as a file tree that any Iceberg reader understands.

```sh
zeros3 table create -name sales.trips -partition "day(at)" s3://in/2024-05-01.parquet     # columns of the file; prints the ID
zeros3 table add TABLE s3://in/2024-05/                       # every .parquet object below; bytes are not copied
zeros3 table replace TABLE -where "at>=2024-05-05T00:00:00Z" -where "at<2024-05-06T00:00:00Z" s3://in/fixed.parquet
zeros3 table files -where "at>=2024-05-09T00:00:00Z" TABLE    # which files a query has to read
zeros3 table evolve TABLE add:note:string rename:fare:price widen:id:long
zeros3 table tag TABLE month-end; zeros3 table branch TABLE audit; zeros3 table add -ref audit TABLE s3://in/new.parquet
zeros3 table branch -fast-forward TABLE main SNAPSHOT         # publish what was audited
zeros3 table expire -keep 10 -keep-generations 1 TABLE        # then gc and repack free the space
zeros3 table import s3://lake/t/metadata/00012-….metadata.json
```

Every command works with `-endpoint URL` or on a stopped store (`-store DIR`). Reading elsewhere, with the server as S3 endpoint and path-style addresses:

```sql
SELECT count(*) FROM iceberg_scan('s3://tree-TABLE');         -- DuckDB
ATTACH 'WAREHOUSE' AS z (TYPE iceberg, ENDPOINT 'http://HOST:9000/_zeros3/v1/iceberg',
  AUTHORIZATION_TYPE 'sigv4', SIGV4_SERVICE 's3', SIGV4_REGION 'us-east-1');   -- to write: INSERT, CREATE TABLE [AS], ALTER
```

```python
StaticTable.from_metadata(metadata, properties=s3)            # pyiceberg; the address that show and every change print
RestCatalog("z", uri=URL + "/_zeros3/v1/iceberg", warehouse="BUCKET", **{"rest.sigv4-enabled": "true", "rest.signing-name": "s3", "rest.signing-region": "us-east-1"}, **s3)
```

- **What a file must show.** All rows in one partition, by the minimum and maximum in its footer: write one file per value. `-set at_day=2024-05-01 -trust` takes your word for it; a wrong one hides rows from
  queries. Files without statistics can be added to tables without partitions, and are then read by every query.
- **Field numbers.** Files of Iceberg writers have them. Others are matched by column names; the table then keeps a name mapping, and a name that a dropped or renamed column had cannot be used for a new one.
- **Refused types**: time stamps in nanoseconds, times in milliseconds, unsigned integers, INT96, JSON, enumerations, half precision, lists of the old two-level form. `-allow-unmapped` adds the file without these columns; its bytes stay.
- **Space.** Objects that were added can be deleted: the table holds their chunks. A file goes when the last snapshot that has it is expired and the older generations of the tree are deleted. `expire` without
  `-keep-generations` frees nothing yet. A transaction that expires may leave up to 16 MiB of removed files in use until a later change.
- **Concurrent changes** of one table wait for each other. Appends all succeed. A removal of a file that is gone already is a conflict; so is `-if-snapshot N` when the branch moved. Use `-operation-id` for changes that a script may repeat.
- **Do not change the tree itself** (`tree batch`, a mount) below `data/` and `metadata/`. `table check -deep` compares everything that the metadata says with the files and their footers.
- **Selections** (`view open t=tree:TABLE -where ...`, below) show the files of the table's current snapshot only, for readers that know Parquet and not Iceberg. Columns are found by field number (or by the name
  mapping, for files without numbers) and shown under the names that they have now, in every file: a renamed column reads under its new name in files written before the rename, a dropped one is not shown, and the old name
  is refused (DF218).
- **Copies.** `transfer -tree`, captures, archives and bundles carry a table with all its snapshots, and it keeps its address. `table fork` makes another one that shares the files. After `tree fork` or
  in a workspace the first change writes the metadata anew; until then its addresses are those of the first table.
- **Row-level deletes** (DF242). Spark's `DELETE`, `UPDATE` and `MERGE` in merge-on-read mode, and Iceberg's Java API, commit position and equality delete files of format version 2 through the catalog;
  `add_deletes` in a commit adds them natively (`zeros3 table` has no command for it yet). A position delete file names data files of the branch in one partition, none that the same change removes;
  equality deletes name their columns and are of one partition, which is given. Plans list each data file's deletes by Iceberg's rules (`files` prints them, `table show` counts them), `check -deep` reads
  them, and forks, imports and `table import` write the names in position delete files anew. Removing a data file takes the position deletes that name it alone. Spark's `rewrite_position_delete_files`,
  `rewrite_data_files` and `expire_snapshots` work; metadata that a catalog commit expires is deleted with the next change, since the writer may still read it.
- **Limits of deletes.** Deletion vectors (version 3) are refused, and so are position delete files above 256 MiB, which are read whole. A data file's path never comes back, so a position delete names it only.
  DuckDB here was not tried (its Iceberg extension could not be loaded); pyiceberg reads the deletes, and its `delete` and `overwrite` write files anew.

### Arrays

An array collection is a Zarr store (format 3) kept as a file tree: one generation is one version of every array and group in it, readers that know Zarr read it at `s3://tree-TREE-GEN/` (the head at
`s3://tree-TREE/`), and retention, archives, bundles, transfers and owners treat it as any other tree.

```sh
zeros3 array import ./store.zarr                               # a host directory, or s3://BUCKET/PREFIX/ by reference; prints the tree
zeros3 array show TREE                                         # nodes, types, chunks, shards, codecs; what is not understood and why
zeros3 array read -box 5,:,: -npy -out map.npy TREE t2m        # elements of a box, C order, or .npy
zeros3 array write -box 2,300:340,700:740 -npy TREE t2m fix.npy  # the next generation; -fill sets the box to the fill value
zeros3 array layout -chunks 24,256,256 -inner 24,64,64 TREE t2m  # other shards, chunks or codecs (-unshard, -codecs JSON); -shape grows or shrinks
zeros3 array pyramid -levels 3 -method mean -factors 1,2,2 TREE ""   # OME-NGFF 0.5 levels 1..3 of the group; again later: only what changed
zeros3 array diff TREE@7 TREE@9                                # chunks whose elements differ, and those whose bytes alone do
zeros3 array check -digest -gen 9 TREE                         # decode everything; SHA-256 of the elements as numpy's tobytes() gives them
```

```python
zarr.open_group(zarr.storage.FsspecStore.from_url("s3://tree-TREE-9", storage_options=s3), mode="r")    # zarr-python 3
ts.open({"driver": "zarr3", "kvstore": {"driver": "s3", "bucket": "tree-TREE-9", "path": "t2m/", "endpoint": URL}})  # TensorStore
```

- **Understood**: data types bool, int and uint of 8 to 64 bits, float16/32/64, complex64/128 and raw r8.. bytes; the regular grid; both chunk key encodings; codecs bytes, transpose, gzip, zstd, crc32c and
  sharding_indexed, nested too. Anything else (another codec or grid, a storage transformer, a `must_understand` extension) is kept byte for byte, shown with the reason and refused for reading and writing.
- **Exact.** Elements keep their bits: NaN payloads, -0 and fill values in hex are what they were. A level by `mean` sums floats in float64 in C order and keeps the first NaN of a block as it is; integers
  are summed exactly and rounded half to even. `stride` copies. The method, factors and source generation are written in the group's `multiscales` metadata.
- **What a change stores.** Inner chunks that a write does not reach keep their bytes, and a shard's file is cut at inner chunks, so a write stores what it changed and the shard's index. A new layout with the
  same inner chunks stores only indexes. A chunk that becomes all fill value is removed, as Zarr's writers do.
- **Writers of the codecs** are this program's: gzip at the array's level and zstd that other readers decode; their bytes are not those of libzstd. `array check -digest` compares content, not bytes.
- **Concurrent changes** of one tree wait for each other; `-expect N` refuses one unless the head is generation N, and `-keep N` deletes older generations. A level whose source generation is gone is computed again in full.
- **Files changed another way** (`tree` commands, a mount) are read as they are by the next `array` change; `array check` finds those that do not decode.

### Views of datasets

A view is an ordinary object made of ranges of another and a little new metadata. Any reader of the format reads it, and it does
not depend on its source.

```sh
zeros3 dataset columns -columns fare,tip s3://lake/trips.parquet s3://lake/trips-fares.parquet   # also -row-groups 0-3,7
zeros3 dataset align refs.json                        # store the sources of a catalog again, chunks cut at its ranges
zeros3 dataset zarr refs.json s3://lake/era5.zarr/    # a Zarr store: one object per reference
```

- `columns` keeps whole top-level columns, in the file's order. Pages, dictionaries, column indexes and Bloom filters are copied as they
  are; the footer and the offset indexes, which hold file positions, are written anew. Encrypted files, and column chunks in other files, are refused.
  The `pandas` entry of the metadata is left out; `ARROW:schema` and `geo` keep the entries of the kept columns.
- `refs.json` is a [kerchunk](https://fsspec.github.io/kerchunk/) reference file for HDF5, NetCDF4, GRIB, TIFF or FITS, with sources named
  `s3://BUCKET/KEY` at the same endpoint. It decides what the arrays are: a wrong catalog makes a wrong view. Templates are refused.
- Parquet files are stored with chunks cut where column chunks start, so a view of them costs a few KB. Files stored by a build before
  that cost about a chunk at each end of a column chunk. For other formats run `align` first; without it a view stores up to half of its bytes again.
  `align` replaces the object under its key (history keeps the old version until it is pruned) and writes once the chunks that the new cuts split.
  An ETag that came from a multipart upload becomes the MD5.
- With `-maintenance optimize` the space of repeated parts is also won back later, by deltas. Views with aligned cuts never use it, and need no
  reconstruction to be read.

### Versions of a dataset: changes, and Iceberg tables

Jobs add, rewrite and delete files below a prefix. Captures keep versions of it, and `dataset` makes them usable: as lists of exact changes, as files, and as an Apache Iceberg table that any engine reads.

```bash
S=$(zeros3 capture create -endpoint "$URL" -name events data=s3://lake/events | jq -r .series)   # version 1
zeros3 capture take -endpoint "$URL" $S                                                          # after each job: the next one
zeros3 dataset changes -endpoint "$URL" -since 3 $S@7                                            # from 3 to 7: files, partitions, records, schemas, SHA-256
zeros3 dataset changes -endpoint "$URL" -since 3 -where region=eu,us -where "dt>=2026-01-01" $S
zeros3 dataset fetch -endpoint "$URL" -since 3 -out ./new $S                                     # files/ and changes.jsonl; -since none: all of the version
zeros3 dataset publish -endpoint "$URL" -partition dt:date $S s3://tables/events                 # a snapshot for each version that the table lacks
```

```sql
from iceberg_scan('s3://tables/events');                                     -- DuckDB, also snapshot_from_id = ...
call c.system.register_table('db.events', 's3://tables/events/metadata/v7.metadata.json');       -- Spark; "metadata" in the answer of publish
select * from c.db.events version as of 'capture-3';
```

- **A consumer** keeps the number (and `commitment`) of the version it has worked up, asks for the changes `-since` it, drops what was `removed` or was there before (`was`), takes in what is new, and keeps the next number. It is done when it has seen the `end` line.
  `renamed` files have no new content. If the base was pruned the request fails; begin again with `-since none`, or keep the base with `capture keep` and name it `SERIES@1`.
- **`fetch`** works in `OUT.fetching-...` and renames that at the end; after an interruption the same command takes over every file that has its SHA-256. Keys that cannot be files are refused.
- **`publish`** copies no data. The table has names of its own for the files, `data/PARTITION/SHA-256.parquet`, so its snapshots stay right when a job overwrites a file in place, and stay when captures are pruned or the dataset is deleted. A rename within a partition
  changes nothing in it. Do it after every capture or once a day: each version gets its snapshot and the tag `capture-N`. The space of a file is freed when no snapshot and no version has it: `-keep N` removes old snapshots, and queries that still read them fail.
- **The table is written by `publish` only.** Reading, and registering it in a catalog to read, is free to all. If another program commits to it, `publish` refuses to go on; to work on it, make a copy or a branch elsewhere.
- **Partitions** come from directories `NAME=VALUE`; all files need the same ones. Values are strings unless `-partition` says `int`, `long` or `date` when the table is made.
- **Columns** are found by name. New ones, and types that Iceberg can widen (`int` to `long`, `float` to `double`, decimals), make a new schema. A column that all files have lost stays and is null. A column with nothing but nulls and no type
  (pandas and Arrow write them) is left out until a file has a type for it.
- **Refused**, with the file and the column: one column with types that do not fit, as `long` in one month and `double` in the next; unsigned 32 and 64 bits, nanoseconds, times in milliseconds, half floats; files that are not Parquet, unless their name or
  directory begins with `_` or `.`; field IDs that contradict each other; a column in the files that is not shown to have the value of its directory. Store such files again with one schema, take a capture, and publish it with `-only`, which passes over the versions between.
- Readers (tried: DuckDB 2.0, pyiceberg 0.11, Spark 4.0 with Iceberg 1.10): pyiceberg does not open files with untyped columns, and reads null lists as empty ones; Spark does not read 8- and 16-bit unsigned columns. For files with milliseconds, untyped columns or
  encodings that Iceberg's vectorized Java reader gets wrong or refuses, the table sets `read.parquet.vectorization.enabled` to `false`; do not override it.
- Tables that other engines write are not the matter of these commands.

### Training corpora: samples, orders and lineage

A corpus is a file tree whose generations are sets of samples, made from shards, files or lines of a snapshot, a capture, a tree or another corpus, by reference. A job reads it in an order that a plan names, the same every time:

```bash
C=$(uuidgen)
zeros3 corpus build -endpoint "$URL" -create -split train=98,val=2:s1 $C capture:$S@7          # generation 1: WebDataset shards, JSONL lines or files grouped by key
zeros3 corpus build -endpoint "$URL" $C capture:$S@8                                             # generation 2: reads only pages that a change falls in
zeros3 corpus read -endpoint "$URL" -split train -shuffle global -seed s -epoch 3 -rank 1 -world 8 $C@2 | python3 train.py   # a WebDataset tar
curl "$URL/_zeros3/v1/corpus?tree=$C&generation=2&split=train&shuffle=window&seed=s&epoch=3&rank=1&world=8&from=40000"      # presigned too: wds.WebDataset([url])
zeros3 corpus verify -endpoint "$URL" $C@2; zeros3 corpus diff -endpoint "$URL" $C@1 2; zeros3 corpus sample -endpoint "$URL" -id ID -proof $C@2
```

- **Samples.** In tars, members with one key (`000123.jpg`, `000123.json`) are one sample of parts `jpg` and `json`, as WebDataset groups them; in `.jsonl`, `.ndjson` and `.txt` files every line that is not empty is one; other
  files with one key in one directory are one. `-samples` forces one way. A sample's ID is a SHA-256 of its parts' names and bytes, so it is the same in whatever shard it lies.
- **What a generation promises.** Its `root` names exactly its samples in their order and its splits; `verify` proves pages, items and every sample against it from the tree alone, and `code/verify.py` of DF218 does without
  zeros3. Sources, parents (`-parent TREE@G`) and `-derive KEY=VALUE` are recorded beside the root: the head says where a generation came from, not its file names.
- **Plans.** `none` is the canonical order; `global` a permutation of the whole split by `seed` and `epoch`; `window` permutes pages, then samples within groups of `-window` pages (8), so a reader holds a few pages.
  Rank `r` of `world` gets positions `r, r+world, ...` of that order, so each sample is read once an epoch by one rank. `-from N` starts at the N-th sample of the rank's share, after a restart. Equal plans on equal roots give equal streams, byte for byte.
- **Splits** are by hash of the ID with a seed, or by the first directory below the source (`dir`). A sample keeps its split across generations. `corpus:ID@G:train` takes the samples of a split into a new corpus.
- **Space.** A generation holds its items as any tree does, so it stays when the source is deleted or pruned; pages are about 1.7 % of shard bytes and 6 % of text. Keep the generations that a model was trained on
  (`tree keep`, captures of the tree, archives), because older generations of a tree go with its retention.
- **Limits.** 256 parts to a sample, lines of up to 64 MiB, keys of up to 4096 bytes, 64 sources. Compressed tars (`.tar.gz`) are not opened: each is a file with its part. An item that a change replaced is indexed anew in full.

### Tables that move (Apache Iceberg)

An Iceberg table is a set of objects that name each other by their full addresses. Copied or restored under another name it is not a table any more, and a copy
of its prefix does not say which objects belong to it. `zeros3 iceberg` reads that graph:

```sh
M=s3://lake/wh/trips/metadata/00012-UUID.metadata.json                              # as the table's catalog has it
zeros3 iceberg verify -endpoint "$URL" -deep $M                                       # are all files there, and do the levels agree?
zeros3 iceberg clone -endpoint "$URL" $M s3://lab/trips                               # a table of its own; data files are shared, not copied
zeros3 iceberg clone -endpoint "$URL" -ref audit-2026 $M s3://lab/audit               # one branch, tag or snapshot
zeros3 iceberg export -endpoint "$URL" -out trips-1.tar $M                            # the whole table as one file
zeros3 iceberg export -endpoint "$URL" -base trips-1.tar -out trips-2.tar $M2         # later: only what the first one has not
zeros3 iceberg import -endpoint "$OTHER" trips-1.tar trips-2.tar                      # to the address that it had
zeros3 iceberg import -endpoint "$OTHER" -to s3://eu/trips trips-1.tar trips-2.tar    # or to another one
zeros3 iceberg clean -endpoint "$URL" -older-than 72h $M                              # what lies there and is not named; -apply removes it
```

- **What it supports.** Tables of format versions 1 to 3 as other engines write them, with all snapshots, branches, tags, schemas and partition specs, delete files, deletion
  vectors and statistics. The commands write no rows, run no query and are not a catalog. Version 4 and encrypted tables are refused, and so are position deletes in ORC files.
- **Which state.** Name the metadata file that the catalog has. With the table's location alone, the file with the highest number counts, if there is only one such.
  Afterwards tell the catalog the `metadata_location` that was printed (`register_table`), or let readers open the location: `metadata/version-hint.text` is written for them.
- **At the same address** an import gives every object byte for byte. **At another one** data files are the same objects, and metadata, manifests and the names in delete files are
  written anew; fields that this build does not know stay as they were. Files outside the table's location are gathered below `data/_from/`. Properties that tell writers to
  put files elsewhere are left out and noted. The log of earlier metadata files starts anew.
- **A clone** has a new table UUID, an imported table keeps its own. After a clone, dropping or expiring one table takes nothing from the other. `-ref` keeps the table's present schema, as a rollback does.
- **All or nothing.** The new table is staged, read through under its new names, and published by one transaction. If something was written below the destination meanwhile, nothing is.
  A command that was cut off is run again; its stage expires after a day.
- **Increments** are taken only by a table that is exactly in the state of the base, checked by content. If another engine committed there, the import is refused: such a table goes its own way. Files that
  the source has expired stay at the destination until `clean`. To keep only a base's index: `zeros3 iceberg inspect trips-1.tar > trips-1.json`; it serves as `-base`.
- **The file** is an [archive](#archives-many-roots-in-one-file): `archive verify`, `protect`, `repair` and `extract` work on it, and its own Python reader gets all files out, below `table/`, with `table/table.json`
  as the list of names, roles and SHA-256.
- Buckets with S3 versioning are refused as destinations, as by transactions.
- **Tables of this store** (`zeros3 table`) are taken as `s3://tree-TABLE`, so `clone` and `export` make ordinary tables of them, and `table import` makes a native one out of an imported or published table, with its delete files (no deletion vectors).
  A clone out of a tree reads all files once, and shares their chunks.

`zeros3 transfer -from URL -to URL {-volume UUID | -tree UUID | -snapshot ID}` copies a generation or a snapshot between two running servers. The
destination says which chunks it lacks, so content that it has from an older generation, a fork or an object is
not sent. Use it for a destination that is online or already has related data. To a server that has nothing of it, a
bundle or an archive is a half to two thirds smaller, because transfers send chunks as they are; `-wire-link-mbit`
compresses them towards the destination. The rules are those of bundles: the destination's head
must be a generation the source still has, or `-as-new` makes a new volume or tree.

- A snapshot stored as a catalog goes as one if both servers can (`"catalog": true` in the result, whose `commitment` is then the one that `snapshot show` prints):
  its root, the map nodes the destination lacks, and the manifests and chunks of new rows. The more it shares with the destination's newest
  snapshot of the same bucket and prefix, the less is sent.
- A checkpoint group is a generation of a tree: `transfer -tree` moves it whole, and another layout of the same tensors after it
  for little more than its headers.
- Only generations are moved and composed. For a disk in use (NBD) run `volume publish -endpoint` first; a mounted
  tree's last commit is its head (`fsync` commits). Both stay in use meanwhile.
- A volume or tree that is being written at the destination, by a disk client, a mount or a command, takes no transfer (`VolumeBusy`).

| from \ into | object | volume | tree |
|---|---|---|---|
| object, version, snapshot entry | `compose` (any ranges), `CopyObject` (whole) | `compose` | `compose` |
| volume generation | `compose`, `volume export-object` | `compose`, `volume fork` | `compose` |
| tree file, checkpoint file | `compose` | `compose` | `compose`, `tree batch` (`clone`), `cp` in a mount |
| all below a prefix, snapshot or directory | `compose -tar` | no | `compose`; a whole tree also `tree fork` |

## Captures: one application, one instant

An application often keeps its state in several places: documents under a prefix,
a database on a volume or in a mounted tree, configuration in another tree. Snapshots
taken one after the other show states that never existed together. A capture is one
instant of all of them:

```bash
zeros3 capture create -endpoint "$URL" -name shop docs=s3://shop/docs db=volume:$VOL conf=tree:$TREE   # prints the series' ID
zeros3 capture take -endpoint "$URL" $SERIES                       # again, whenever you like
zeros3 capture show -endpoint "$URL" $SERIES@3                     # the record, and whether a member is gone
zeros3 capture send -from "$URL" -to "$OTHER" $SERIES              # only what the other server lacks
zeros3 capture archive -endpoint "$URL" -out shop-1.tar $SERIES    # one file; with -store also -base shop-0.tar
zeros3 capture restore -from shop-1.tar -out ./shop $SERIES        # docs/, conf/, db.img and capture.json
zeros3 capture restore -store /srv/copy -out ./part $SERIES@3 docs/2026 conf
zeros3 capture prune -endpoint "$URL" -keep 14 $SERIES
zeros3 capture diff -endpoint "$URL" $SERIES@3                     # what changed since, by key, path and range; or SERIES@3 SERIES@5
zeros3 capture keep -endpoint "$URL" -name before-upgrade $SERIES@3   # stays, whatever is pruned; prints a series of its own
zeros3 capture revert -endpoint "$URL" -plan $SERIES@3             # what going back would change, and whether it would be refused
zeros3 capture revert -endpoint "$URL" $SERIES@3                   # all members as they were in 3, at one moment
```

- **What the instant means.** If one write was acknowledged before another began, no
  capture has the second without the first, across all members. That is what a crash
  of the server would leave, so databases with a log and journaling file systems recover from
  it. Writers wait well under a millisecond, not for the capture to be stored.
- **What it does not mean.** Data that a client still holds back is not in it: a guest's page cache,
  or files in a mounted tree before `fsync`. All members are of one server. An application over several servers, or one that
  does not survive a crash, must be paused around `capture take`; `-declare TEXT` records your word that it was, and nothing checks it.
- **Complete, by the application's own list.** `-expect docs=SUMS` names a file in the member with lines as `sha256sum` prints them,
  or a PostgreSQL `backup_manifest`. A capture is refused unless all listed files are there with their digests, and a
  restore checks the restored files against the same list. `-expect-exact` refuses files that are not listed. CRC-32C, PostgreSQL's default, finds
  damage but is no proof; use `--manifest-checksums=SHA256`.
- **The members stay what they are.** They have the IDs and commitments of ordinary snapshots and
  generations. Rules that keep the newest so many (`volume retain`, `tree retain`, `-keep`) leave out what a capture names, so a captured generation goes when its
  last capture does; deleting one by its number still works, breaks the captures that name it, and `show` says so. `prune` removes what was made for old
  captures, never generations that the application published. A [capsule](#experiments-a-corpus-a-checkpoint-and-arrays-as-one-capsule) keeps its members from deletion by number, too. The series itself is a small file tree, so
  bundles, archives, `transfer` and protection treat it as one.
- **`send`** brings the members first and the record last: where the record is, everything is. After an interruption run it again. The
  copy continues the history, so keep the last capture that was sent. A member that was written at the destination takes no further captures.
  `zeros3 transfer -snapshot ID` moves a single snapshot the same way, under its ID.
- **A record collection** (`found=records:ID`, DF239) is a member, too: its head at that instant. `restore` writes it as `found.records`,
  its export file; `capture archive` holds it as an archive root (DF243); `diff`, `revert`, `send` and workspaces refuse a series
  with one (see Record collections).
- **`restore`** works in `OUT.restoring-...` and renames that at the end. After an interruption run the same command
  again: what is there and has the right digests is kept. Extra space is one file or chunk at a time. To put documents back into a bucket use `snapshot restore` with the member's ID.
  A running server's capture is restored from an archive of it, or from a copy.
  `zeros3 view open capture:SERIES` and `view copy` do it without either (below).

## Derivations: archives unpacked once, and kept up

Release tarballs, wheels and dataset shards are stored as objects, but nobody can list, mount, sync or diff what is in them
until they are unpacked, and the next release is unpacked again from the start. A derivation declares that work once and keeps
its result, a file tree, up to date with its inputs:

```bash
cat > recipe.json <<'R'
{"version":1,"inputs":[{"name":"rel","bucket":"pypi","prefix":"botocore"}],
 "steps":[{"input":"rel","op":"unpack","include":["*.whl","*.tar.gz"],"to":"unpacked"},
          {"input":"rel","op":"copy","include":["*.txt"],"to":"notes"}]}
R
zeros3 derive run -endpoint "$URL" -recipe recipe.json -name botocore   # prints the record; its series is the derivation
zeros3 derive run -endpoint "$URL" $SERIES -keep 10                     # again after new releases: only what changed is made
zeros3 derive run -endpoint "$URL" $SERIES -plan                        # what it would keep, move, make and remove
zeros3 derive verify -endpoint "$URL" $SERIES@3                         # decode again from the recorded inputs, compare every file
zeros3 derive show -endpoint "$URL" $SERIES                             # the record: recipe, inputs, units, output generation
zeros3 derive prune -endpoint "$URL" $SERIES -keep 3
```

- **A recipe is data.** Inputs are a tree (`"tree": ID`, optionally `"generation"` and `"path"`) or the objects below a bucket's prefix.
  Steps select files of one input by glob (`include`, `exclude`) and `copy` them or `unpack` them: tar, tar.gz, tar.bz2, zip, whl, jar,
  gz, each archive into a directory named by its path without the suffix, `strip` dropping leading components. Nothing else runs.
- **What is reused.** Each selected file of a step is a unit, keyed by operator, version, parameters and the file's own SHA-256. A unit whose
  key is at its place stays as it is; one found elsewhere in any kept record is copied by naming its chunks; only new keys are made. A zip that
  changed takes members whose compressed bytes are known from before. Members of uncompressed tars and stored zip members name the input's chunks
  (short pieces are copied, as composition does); compressed members are decoded and stored.
- **Exact and reproducible.** The output depends on the recipe and the inputs only: directories the archives do not name are 0755 with time 0, and
  a fresh derivation of the same inputs makes a tree with the same content digest. Two units that would write one place, or one into another,
  are conflicts; unsafe names (`..`, absolute), hard links out of the unit, unknown formats and broken archives are refused. Either way nothing is published.
  Symbolic links are kept as written, as `tar x` does. `-plan` and a resent request (same operation) write nothing; a second run beside one that writes is refused with `VolumeBusy`.
- **Records keep what they name.** Each run is a capture of the series (section 16zj): its members are the input generations, a snapshot of
  the object prefix, and the output generation. Retention leaves them out while the record is kept; `prune -keep N` ends that, and outputs and
  snapshots that only old records made go with them. `capture send`, `archive`, `restore` and `view` take a derivation like any capture.
- **Long runs** commit a partial generation and record every GiB made (`complete` false). They are usable as they are, and the next run goes on from there.
- **Below an owner's prefix** (DF239) a run's series is the owner's, or new and made the owner's, its inputs must be the owner's trees and buckets,
  and the output tree and the snapshot of the prefix are the owner's; another owner neither reads nor runs it.

## Views: reading one state while everything goes on

A consumer that reads for minutes or days needs all of its input from one state of an application. A view is
such a state with the right to read it for a time:

```bash
zeros3 view open -endpoint "$URL" docs=s3://shop/docs db=volume:$VOL conf=tree:$TREE   # as all are at this instant; prints the record
aws s3 ls --recursive s3://view-$VIEW/ --endpoint-url "$URL"         # docs/..., conf/..., db.img
zeros3 view cat -endpoint "$URL" -offset 4096 -length 512 $VIEW db.img
zeros3 view copy -endpoint "$URL" -out ./input $VIEW docs conf       # as files, from the running server
zeros3 view end -endpoint "$URL" $VIEW
zeros3 view run -endpoint "$URL" docs=s3://shop/docs conf=tree:$TREE -- python3 report.py   # opens, renews and ends it
```

- **Members** are a bucket or prefix, volumes and trees as they are at the instant (what an instant means is said under "Captures"), a
  fixed generation (`volume:UUID@7`), a snapshot (`snapshot:UUID`), or all of a capture (`view open capture:SERIES@3`).
- **Reading.** The bucket `view-UUID` answers every S3 client, with lists, ranges and conditions. Keys have the names that `capture restore`
  gives files: `MEMBER/KEY`, and `MEMBER.img` for a volume. Modes, links and attributes of trees are not in S3 names; `copy` has them.
- **One state or none.** Nothing in a view changes. If it has ended, everything in it answers `NoSuchBucket`; it never goes on with newer data. The record's `cut`
  names the state: two views with one `cut` show the same, and `-cut` refuses any other. A client that saved a record can open its members again by their generations, if the store still has them.
- **Time.** A view ends `-ttl` (10 minutes, at most 24 hours) after its last use; every request that names it counts. It outlives a restart of the server unless
  that took longer than what was left. A consumer that computes for longer than the ttl between reads calls `view renew`.
- **What it holds.** Its members cannot be deleted: `volume retain`, `tree retain` and `capture prune` pass over them, a deletion by ID answers "busy", an owner cannot be detached while its volumes or trees
  are read. That is true for commands on the stopped store as well; `view list -store` and `view end -store` show and end what is in the way. Space
  that a view keeps comes back with the first collection after it. The snapshot of a prefix of 2048 objects or more stays a minute longer, so that the next view costs only what changed.
- **Many consumers.** `-max-age 60s` joins an open view of the same members that is not older, and `view open VIEW` gives another process a lease of its own on the same state.
  A store has at most 256 views, an owner 64.
- **Tables.** A member with Parquet files can show a [selection](#selections-only-the-row-groups-that-matter) of them.
- `views/` in the store holds a small file per open view, and is absent when there is none. Builds before DF205 serve such a store, but let members be deleted; `handoff` and `protect` of those builds refuse
  it while the directory is there.

### Selections: only the row groups that matter

A prefix, snapshot or tree with Parquet files, at one instant, by columns and by a condition:

```bash
zeros3 view open -endpoint "$URL" -columns pickup,fare -where "fare > 50 AND pickup >= '2024-03-01' AND zone IN (74, 75)" trips=s3://lake/trips
duckdb -c "SELECT avg(fare) FROM 's3://view-$VIEW/trips/**/*.parquet' WHERE fare > 50 AND pickup >= '2024-03-01' AND zone IN (74, 75)"   # the same condition again
zeros3 view plan -endpoint "$URL" $VIEW            # per file: which row groups, by their numbers in the source; for readers that take such lists
zeros3 view run -endpoint "$URL" -where "id = 'x17'" -of sel all=s3://lake/t sel=s3://lake/t -- python3 job.py   # both forms of one state
```

- **What is shown.** Under their names, Parquet files with the asked top-level columns, those of the condition added, and the row groups that can have a matching row. They are not
  written: each is ranges of its source and a new footer. A file without such a row group is not listed, except the first of each schema, which is shown without rows, so that readers find the same columns.
- **What is promised.** No row for which the condition is true is missing. **Other rows are there: apply the condition in the reader, too.** Equal requests on equal content give equal files; `selected` in the record counts what was kept.
- **Conditions.** `AND`, `OR` and parentheses over `COLUMN = != < <= > >= LITERAL`, `[NOT] IN`, `[NOT] BETWEEN`, `IS [NOT] NULL`; no `NOT (...)`, no functions, a column before a literal. Names are exact; `"odd name"`, `struct.field`. Numbers are exact, texts in single
  quotes and ordered by their bytes, times as `'2024-03-01 12:00:00'`, with a zone if they have one. A comparison with null is not true. NaN may count as greater than all numbers, as it does in some readers.
- **Files that differ.** A column that a file lacks is null in it; if the path says `NAME=VALUE`, that is its value; where both have one, either may match. What cannot be decided is kept, and counted (`row_groups_unjudged`): a name in another case, a list, a literal of another type, a time with a zone
  against one without within 16 hours, decimals beyond 64 bits, damaged or unknown encodings. Encrypted files, and files of other kinds, are shown as they are; `_metadata` is not.
- **What it rests on.** Not on the statistics in footers, which may be missing or wrong. The first use of a column decodes it (2 to 160 ns of one core per value) and keeps facts about each column chunk:
  counts of nulls and NaNs, up to 16 intervals that cover all values, a filter for equality. Later selections, also of rewritten files that share the column's chunks, read facts and footers only.
  `-trust-statistics` decodes nothing and believes footers instead; a selection without it reports footers that its facts contradict (`statistics_wrong`).
- **Space.** Facts are in `plan-cache/facts` and `facts.old`, at most 64 MiB each; those not used go first. Delete them at any time.
- **Limits.** 200,000 files of a member; footers of up to 2 million values, larger files are shown whole; 256 MiB of new footers in one selection. Opening waits for the decoding, and online maintenance waits for the opening. A selection
  of a table in a format with a catalog of its own (Iceberg, Delta) sees files, not that catalog: name a prefix whose files are all current. A table of this store (`t=tree:TABLE`) is the exception: its current files are shown,
  and a row group that its deletes touch is left out or written anew without the deleted rows (uncompressed and plain; `rows_deleted`, `row_groups_deleted`, `row_groups_rewritten`). That needs columns that are
  not repeated in such a row group, and equality deletes by top-level columns of one type; otherwise the selection is refused. At most 64 MiB of deletes in one selection. A default that the catalog gives a column for older files is not known either: they count as null.

### A release as a group, and back

```bash
zeros3 capture take -endpoint "$URL" $SERIES                                   # the state before
S=$(zeros3 stage create -endpoint "$URL" s3://shop/docs)                       # the next state, prepared beside it
zeros3 stage put -endpoint "$URL" -mirror "$S" ./next/docs s3://shop/docs
zeros3 tree sync -endpoint "$URL" ./next/conf "$(zeros3 stage tree -endpoint "$URL" "$S" $TREE)"
zeros3 image capture -endpoint "$URL" -volume "$(zeros3 stage volume -endpoint "$URL" "$S" $VOL)" next/disk.img
zeros3 stage check -endpoint "$URL" "$S" && zeros3 stage commit -endpoint "$URL" "$S"      # all parts change at one moment, or none
zeros3 capture revert -endpoint "$URL" $SERIES@1                               # and back, the same way
```

- **Going back is a step forward.** Every tree and volume that differs gets its next generation with the old content, every object the version it had, and the series its next capture, with `restores`. Nothing is
  copied, and no generation, version or capture is changed or renamed: `revert` to the capture before undoes it. What an object had is retained as after any overwrite.
- **What you leave is known.** The commit is conditional on each member being exactly what one capture has, the newest if that is still so, or one that is taken first. With `-expect-generation M` it must be
  capture M. Otherwise nothing changes: 409 or 412. If other clients write to the members all the time, stop them first; after three tries it gives up.
- **Refused:** members in use, since a guest or a mount would go on with what it has in memory (unmount or detach first; tree and volume clients open again afterwards); buckets with S3 versioning; more than 31 trees
  and volumes that differ; a budget without room; a capture that is no longer complete. A member that the series got later stays as it is.
- **Readers** of one part after another can see the old one and then the new. For one look at all of them, open a [view](#views-reading-one-state-while-everything-goes-on); one that is open stays with its state.
- This is one server's decision. Replicas follow with the next `replica update` or `capture send`; between servers nothing changes at the same moment.

### What changed, and what stays

- **`diff`** reads maps and descriptors, no content, and of maps only what the two sides do not share. For objects and trees it lists what was `added`,
  `removed`, `renamed` or changed in `content` or `attributes` (`-limit`, 100 per member), for volumes the ranges. `needs_bytes` is what a store with
  only the first side would have to get for the second, at most. Without a second capture it compares with what is there now; edits of a volume in
  use count from its next generation on, and the member says `open`. It reads archives, too: `-from old.tar -from new.tar`.
- **`keep`** gives the members of one capture a second record in a series of its own, without a copy. `prune` never removes what two
  captures name. `capture delete SERIES` removes a series with what was made for it and nobody else names.

### Workspaces: work on a copy, here or elsewhere, and bring it back

A *workspace* is a fork of a captured application as a whole: trees and volumes of its own, and a bucket `work-ID` with the objects of member `NAME` below `NAME/`. Nothing is copied, and nothing that can change is shared.

```bash
W=$(zeros3 workspace create -endpoint "$URL" -name fix $SERIES | jq -r .series)     # of the state now; or SERIES@N, or -member conf for a part
zeros3 workspace show -endpoint "$URL" $W                                           # "at": where each member is; change them with any command or client
zeros3 workspace diff -endpoint "$URL" $W                                           # what is different from what it was made from
zeros3 workspace export -endpoint "$URL" -out fix.tar $W                            # that, as one file
zeros3 workspace import -store /srv/laptop fix.tar                                  # into another store that has the capture it was made from
zeros3 workspace export -store /srv/laptop -since 2 -out more.tar $W                # and back, only what came after capture 2
zeros3 workspace import -endpoint "$URL" more.tar
zeros3 workspace apply -endpoint "$URL" -plan $W                                    # what would happen to the application, which went on meanwhile
zeros3 workspace apply -endpoint "$URL" $W                                          # all members at one moment, or nothing
zeros3 workspace delete -endpoint "$URL" $W
```

- **The file** has the chunks, map nodes, manifests and roots that the base lacks, coded against what the base has in the same places (`-compression lzma`, the default). It names its base by commitment, and
  cannot be read without a store that has it: a receiver gets the base first, by `capture send`, `capture archive` or an earlier file. `-full` leaves nothing out and needs nothing. `inspect` checks a file without a store,
  except for what is in blocks that are coded against the base; `archive protect` and `archive repair` work on it.
- **An import** gives the same IDs, generations and commitments, checked by the receiving store from its own content before anything is published. Refused, before anything is sent: a base that is missing, one with another
  content under the same name, and a copy of the workspace that was changed there since. One workspace is one line of work; for two people, fork twice.
- **Two copies that both went on** (DF239): export the other copy against a capture that both have, `export -since N`, and `import -beside` it here. It lands as a new series beside this copy, with its trees and volumes
  under new IDs; `apply` of that series brings the other copy's work into this one by the same rules, with capture N as the base. Files that both copies made since then are two files, also where they got the same
  inode numbers on both sides, which they do, since both copies number on from one place. What both changed is a conflict, as always. Once applied, delete the series beside; to go on there, fork anew from this copy.
- **`apply`** compares with the newest state that both sides have had: the fork, or what was applied or updated last. What only the workspace changed is taken, what only the application changed stays, object by object. A tree
  that both changed is merged file by file, as `tree merge` does. The same key, or the same fact of a file, changed otherwise on both sides, or one volume on both: that is a conflict. Then nothing changes, all are listed, and the
  command exits with 3. `-take docs=theirs` (the workspace's) or `docs=ours` decides those of a member; of a volume it takes the whole.
- Volumes are never merged: the store does not know what a file system on them needs to be consistent.
- A tree that took a workspace's generation over one of its own says so in its root, as after `tree merge`: that marks the store with `treemerge`, and builds before DF208 refuse it.
- For who has only the bytes of the first state, and no store: `patch create` between the application's root and the workspace's, or `volume checkout` for a raw disk beside a store.
- The state that is left is captured first if it is not, so `capture revert` to `before` undoes an application. After that the workspace can be applied again.
- **`update`** is the other direction: what happened in the application comes into the workspace, with the same rules. If both sides take older states of each other crosswise, there is no newest common state, and both are refused.
- **Refused** as for `capture revert`: members in use that would change, buckets with S3 versioning, more than 31 trees and volumes, a client that changes the application all the time (after three tries).
- Object names stay as they are, whatever they look like: `a`, `a/` and `a//b` are three keys. They become file names only with `capture restore`, which refuses those that cannot be files.
- A workspace lives until `delete`. Its captures keep what they name; `capture prune` works on them. Below an owner's address `create`, `apply`, `update`, `diff` and `delete` are served for the owner's
  applications and workspaces, whose forks and bucket are the owner's (DF239); `import` and `export` there are not, as snapshots do not move below the prefix.

## Experiments: a corpus, a checkpoint and arrays as one capsule

A run consumes things that must fit together: a corpus in an order, a checkpoint in some layout of ranks, arrays, configuration.
A *capsule* is a [capture](#captures-one-application-one-instant) of their trees that also says what each part means, apart from its files, and keeps all of it:

```bash
E=$(zeros3 experiment create -endpoint "$URL" -name pythia -role ckpt=checkpoint -role data=corpus,order=order.txt,seed=219 -role grid=array \
      ckpt=tree:$CKPT data=tree:$CORPUS grid=tree:$ARRAYS | jq -r .series)
zeros3 experiment take -endpoint "$URL" $E                        # the next state, with the same roles
zeros3 experiment diff -endpoint "$URL" $E@1 $E@2                 # ckpt: layout (other files, the same tensors); data: samples kept, added, removed
zeros3 experiment samples -endpoint "$URL" -epoch 3 -start 1000 -n 64 $E@2 data > batch.tar   # exact samples, each checked
zeros3 experiment create -endpoint "$URL" -name tuned -parent $E@1 -role ckpt=checkpoint ckpt=tree:$TUNED data=tree:$CORPUS
zeros3 experiment export -endpoint "$URL" -out run.tar $E@2       # one archive (gzip; -compression lzma is ten percent smaller and many times slower)
zeros3 experiment restore -from run.tar -out ./run $E@2           # files, each part checked; exits 1 unless all are recovered
zeros3 experiment check ./run                                     # again, later, without a store
```

- **Roles.** `checkpoint`: a complete group (see [checkpoints](#model-checkpoints)); each tensor is named by the SHA-256 of its bytes in row-major order, whatever files, ranks or mesh hold it,
  and the files with their parts are recorded beside it. A group that is incomplete, or whose parts do not say how they fit, is refused. `corpus`: shards in the order of a list in the member (`order=PATH`,
  one path a line) or of their names. A WebDataset tar gives a sample per key (`KEY.txt`, `KEY.json` ...), a file of JSON lines (`.jsonl`) a sample per line that is not empty, any other file one sample.
  A sample is an exact byte range of its shard, so a range of a tar is itself a tar. A corpus that `zeros3 corpus` built ([training corpora](#training-corpora-samples-orders-and-lineage)) is named by its root instead, and its order by
  the plan of `split=`, `shuffle=`, `seed=` and `window=` (seed alone: a global shuffle); `samples` then reads its own stream, every sample checked by its ID, and `-verify` proves it with `corpus verify`.
  Its lineage (parents) is recorded, not kept: a built corpus holds its data itself. `array`: Zarr v3 (`zarr.json`) and v2 (`.zarray`) arrays, by their metadata and encoded chunks, and where [arrays](#arrays) decode them (v3, understood codecs) by the SHA-256 of their elements in C order, as `array check -digest` gives it. `data`: files only.
  Roles are for trees; put objects into one with `compose` first.
- **Two identities.** `physical` is the SHA-256 of the member's files with their sizes and digests (`experiment/MEMBER.files` in the series), `logical` that of what the role means. A checkpoint saved again in
  another layout has the same logical identity, and `diff` says `layout`.
- **Order.** `experiment/MEMBER.samples` lists the samples in the order of shards. With `seed`, epoch E is a permutation of SplitMix64 started at seed + E * 0x9E3779B97F4A7C15, by Fisher and Yates
  (j = next() mod (i+1), i from the last down). That is all a reader needs; `-list` prints positions, shards, keys, ranges and digests.
- **What is kept.** As long as a capsule is there, its members and the capsule it names with `-parent` are not deleted: retention rules pass over them, and deleting them by number, or their trees, answers
  "in use" with the capsule that keeps them. `capture prune` and `capture delete` of a series leave a capsule that another one names as its parent. Nothing needs to be renewed, and no derived index is needed:
  `plan-cache/` and the layouts that readers keep can be deleted. Builds before DF219 do not know capsules: they delete such generations by number, and a capture they take of a capsule's series is no capsule.
- **What is there.** `show` says per part whether its record, root, metadata and data are there (`ready`); `-verify` reads everything and derives both identities again (not with `-endpoint`). A restore counts a part only
  if its files and their meaning are the recorded ones: other files with the same meaning are `differs`, never recovered.
- An unchanged member costs nothing in the next capsule. A new one is read once: about 1.7 s for 166 MB of checkpoint, 57 MB of corpus in 22 shards and 60 MB of arrays on four cores.
- Not decoded: elements of v2 arrays and of codecs that arrays do not understand (their chunks are compared as stored), Parquet rows, tensors whose parts give no shape. Below an owner's address capsules are served as captures are: of the owner's trees, with a parent of the owner's.

## Releases: sources, caches, programs and images as one capsule

A release is a [capsule](#experiments-a-corpus-a-checkpoint-and-arrays-as-one-capsule) whose parts are software: `zeros3 release` is the same command as `zeros3 experiment`, with two more roles
and what each part was made of.

```bash
E=$(zeros3 release create -endpoint "$URL" -name app -role src=data -role mods=packages -role cache=gocache \
      -role bin=data,from=src+mods+cache,builder=go1.27 -role image=image,from=bin \
      src=tree:$SRC mods=tree:$MODS cache=tree:$GOCACHE bin=tree:$BIN image=tree:$REGISTRY | jq -r .series)
zeros3 release take -endpoint "$URL" $E                   # the next release; diff: blobs and actions kept, added, changed
zeros3 release export -store $STORE -layout ./out $E@2    # or -from ARCHIVE: images as OCI layouts with exact blobs, a GOCACHE, files
zeros3 release check ./out                                # both identities again from the directory alone
tar -C ./out/image -cf - . | docker load                  # or ctr import; image IDs are the published digests
```

- **`image`**: the tree of a registry ([container images](#container-images)) or a plain OCI image layout. Its meaning is the references of `index.json` (repository, tag, digest, platforms) and the closure of
  their manifests: every index, manifest, configuration and layer by digest, size and media type (`experiment/MEMBER.blobs`). Blobs kept as they came are verified by their file's digest; those kept as an
  uncompressed layer and a recipe are rebuilt and compared with their digest by `show -verify`, `check` and `export`. Referrers (signatures, SBOMs) are references with their
  subject and artifact type, in the closure as `oci rm` and `prune` count it, and the export carries them as untagged entries, as `oci pull -referrers` writes them. A registry below an owner's prefix is a part of that owner's releases only. A blob of the closure that is not there refuses the part; non-distributable layers are listed as foreign.
- **`gocache`**: a go command's cache. Its meaning is the map of actions to outputs and sizes (`experiment/MEMBER.actions`), not the times of use; every action's output must be there in its size and digest.
- **`packages`**: a [package set](#package-sets-go-modules-and-python-packages-for-builds-without-the-internet) (`zeros3 packages`). Its meaning is the set's root; every file its head names must be there with its digest, and `show -verify` and `check` do what
  `packages verify` does. Exported, it is the set's own directory: `GOPROXY=file://DIR/MEMBER/go`, `pip --index-url file://DIR/MEMBER/pypi/simple`.
- **`from=` and `builder=`** record what a part was made of: the caller's word. What can be checked is reported beside it per material: `contained` when an image's layers hold every file of the material
  byte for byte (`partly contained`, `not contained`; `unchecked` for layers this build cannot decompress, such as zstd); `recorded` otherwise. `export -layout` writes `provenance.intoto.jsonl`, one in-toto
  statement with an SLSA provenance predicate per such part. It is not signed: it says what the capsule recorded and checked.
- Retention and deletion of a registry, a cache or any member keep what a capsule names, as for every capsule; `oci` passes over those generations when it keeps one.

## Pools: several stores, one record of where things are

If you run more than one server, a pool keeps verified copies of chosen roots on several of them, and knows which:

```bash
zeros3 pool create -name lab -copies 2 a=https://a.example:9000,domain=room1 b=https://b.example:9000,domain=room2 c=https://c.example:9000,domain=room3
zeros3 pool put -at https://a.example:9000 -from "$URL" snapshot:$ID volume:$VOL tree:$TREE@7 capture:$SERIES
zeros3 pool status -at https://b.example:9000 -deep           # any member; exits 1 if a copy is missing or damaged
zeros3 pool where -at ... capture:$SERIES@3                   # who has it now
zeros3 pool get -at ... -to "$NEW" capture:$SERIES@3          # or nothing named: everything
```

- **What is placed.** Snapshots, volume and tree generations, and captures; not buckets as such. Run `put` again for each new
  generation or snapshot: only what changed is sent. All generations of a volume, tree or series, and all snapshots of one
  bucket and prefix, stay together, so every member restores what it has by itself, with the ordinary commands.
- **Where.** Members of different domains; those that have much of the content already, unless they are fuller than the
  average by more than `-slack` percent of their capacity. `put -dry-run` shows the reasoning. The decision stays: adding a member moves nothing. Give a
  member `capacity=BYTES` if it may not take its whole file system. A lineage must fit on a member as a whole.
- **When a copy counts.** The member has read back what it did not have proven before. `status` asks for every copy by its commitment; `-deep`
  has every byte read. A member is known by the ID in its store: another store at its address is refused.
- **Domains are your word**: what you name apart should fail apart. The pool refuses two domains on one device, and cannot see a shared
  host, rack or account.
- **Credentials** are never in the catalog. Members share the `AWS_` ones, or have their own in `-credentials FILE` (mode 600).
- **Copies go from store to store.** The member that is to have a copy fetches it from a holder itself, with a grant that the command
  derives from the holder's credentials: it reads only those roots, at that store, for an hour, and nothing else. Only requests and answers
  about the roots pass the command (0.2 MB for 280 MB of copies). `-via-client` sends the bytes through the command, as servers older
  than DF229 need anyway.
- **Members keep what the pool records.** A member's own `retain`, `delete -gen`, `delete` and snapshot deletion pass over or refuse a root
  that a pool has a copy of there ("kept by pool NAME (ID)"), until the pool forgets it. To release a pool's holds at a member without the
  pool, delete its catalog there: the object `zeros3-pool/<pool ID>.json`. A root that two pools record stays until both forget it.
- **Before you count on a root**, `pool eligible ROOT` writes a receipt: for each copy whether it is there, kept by its member, and
  proven within `-max-age` (`-deep`: proven now), and whether enough of them lie in different domains and on different devices.
  It exits 1 if not.

A member that is away stays a member: nothing is copied elsewhere until you decide.

| what happened | what to do |
|---|---|
| `put` was interrupted, or a member was away | the same command again, or `pool repair` |
| a member is gone for good | `pool lost NAME`, then `pool repair`: new copies on others |
| a member is to be retired | `pool drain NAME`, then `pool repair`: it gives up its copies when the others are verified |
| the home is gone (it has the catalog that is changed) | `pool home -unreachable NAME`, then as above. Reading and `get` need no home |
| `status -deep` finds damage | `zeros3 repair -from` another member beside that server; `get` takes the other copy meanwhile |
| a root is no longer wanted | `pool forget ROOT`, or a whole lineage. What a member had before the pool stays |

The home keeps the catalog as an object in the bucket `zeros3-pool`, and the others get copies. If the home vanishes just after a change, before any copy
was made, that change is lost to the record; the data are on the members and `put` finds them. Do not take over a home that is only cut off
from you: when both can be reached again the newer epoch counts, and what the old one recorded meanwhile is dropped from the record.
A pool is not a cluster: no S3 request is redirected, nothing fails over, and content that is not in a placed root has no copy.

## Owners: whose is what in one store

A store that several projects use has buckets with names, and volumes, trees and snapshots with IDs only. An owner records which of them belong together:

```bash
zeros3 owner create -endpoint "$URL" shop
zeros3 owner adopt -endpoint "$URL" -with-snapshots shop bucket:shop-docs volume:$VOL=database tree:$TREE     # =LABEL is optional
zeros3 owner show -endpoint "$URL" shop
zeros3 owner list -endpoint "$URL" -unowned                      # and what belongs to nobody
aws --endpoint-url "$URL/_zeros3/owner/shop" s3 ls                # only this owner's buckets; new ones are its own
zeros3 volume create -endpoint "$URL/_zeros3/owner/shop" -size 10G
```

- **Nothing is guessed.** Roots have the owner that you gave them, or none. Made below the prefix they belong to the owner; so do snapshots of its buckets and forks of its volumes and trees, wherever they
  are made. Imported and transferred roots have none until adopted. A bucket that is deleted and made again is a new one, without owner.
- **Moving roots:** `adopt -from OTHER` takes them over, `release` gives them up. If `adopt -from` is interrupted, run it again.
- **Below the prefix** S3 works as usual, and of zeros3's commands `volume`, `snapshot create|list|show|delete|export`, `capture`, `compose`, `append`, `archive create`, `stream`, `owner show` and
  `sync` (which sends whole objects there), `stage` (a stage of the owner's buckets and roots is the owner's), and `transfer -volume|-tree` between two owners' prefixes,
  on one server or two (DF231); `tree create|list|show|ls|stat|diff|merge|fork|retain|delete|apply` on the owner's trees, and workspaces (DF239). A tree batch there gives its bytes: one that names
  chunks or ranges of other roots is refused, as a transaction moves those. Not `replicate`, `snapshot restore`, `transfer -snapshot`, `replica`, `pool`, `gocache`, `repair`: use the store's own address.
- **A transfer between prefixes tells nothing of the store.** Each end answers for the owner: a chunk counts as there only if the owner has had it, as part of a
  generation of its own that the server looked at or as bytes it sent, so content that the store keeps for others is sent again (and stored once). The first
  transfer of a tree into a store that already holds its files for others therefore costs the whole tree (207 MB against 8.6 MB in raw/lab.txt of DF231);
  later generations cost what changed, as at the store's address. After a restart an owner sends again what it had sent but not published.
- **It is not access control.** The same credential reaches everything without the prefix. Do not give it to anybody who must not see the rest.

Taking an owner out of a store, and putting it into this or another one:

```bash
zeros3 owner detach -endpoint "$URL" shop                        # its buckets become snapshots, their names are free
zeros3 owner archive -endpoint "$URL" -out shop.tar shop         # one file; of an attached owner: its state now, and it stays in use
zeros3 owner delete -store /srv/zeros3 -archived shop.tar shop   # server stopped; refuses unless the file has all of it
zeros3 owner restore -store /srv/other -rename shop-docs=docs shop.tar    # or -endpoint: into a running server
zeros3 owner attach -endpoint "$URL" shop                        # or bring it back where it lies
```

- **What comes back:** objects with their bytes, version IDs, times and metadata, all generations of volumes and trees, all snapshots, and from an archive also
  the older versions of objects as they were at its checkpoint. A detached owner has no buckets and so no older versions: `detach` refuses while there are any, unless you say `-drop-history`, and
  `restore -detached` likewise. Unfinished uploads never go along (`-abort-uploads`).
- **Moving an owner out with all its versions** needs no `detach`: `archive` it, `restore` it in the other store, and `delete -archived FILE` here. If anything was written since the archive was
  made, `delete` refuses; make a new archive with the writers stopped. Any import that a crash cut short is run again.
- **While `detach`, `attach` or `delete` runs,** writes to these buckets get `503 SlowDown`, and downloads that began go on. Stop the writers first. Volumes and trees must not be open. After a crash writes stay refused until the command has run
  again; `attach` also undoes an interrupted `detach`.
- **`delete -plan`** says what would go and what is in the way, such as a capture series of somebody else that names one of its volumes. Space returns with `gc`, and in a store with shared packs only with `repack`.
- A `checkpoint` keeps one snapshot per bucket until the next one. Those of a detached owner cannot be deleted: they are the buckets.

## Decisions: which generations count, agreed by a majority

A pool's catalog has one home; a replica follows one source. When several servers should agree which store writes an
application's roots, and which generations of them are committed, keep a register that a majority of fixed members decides:

```bash
zeros3 decide init -config app.json -name app a=https://a.example:9000 b=https://b.example:9000 c=https://c.example:9000
zeros3 decide take -config app.json -writer a            # a writes from now on: epoch 1
zeros3 decide commit -config app.json -writer a -epoch 1 -copies 2 volume:$VOL tree:$TREE@12
zeros3 decide read -config app.json                      # linearizable; one round, nothing written
zeros3 decide take -config app.json -writer b            # only if b holds every committed generation: epoch 2
zeros3 decide status -config app.json                    # what each member accepted
```

- **What it guarantees.** A change returns once a majority has it on disk; every later read and change sees it. Two clients
  can never decide two different values. Any member may be away while a majority answers; without a majority nothing is decided
  and the command says the outcome is unknown (try again: the same `-change` ID is applied once).
- **Writers.** A commit by any writer but the current one at its epoch is refused, wherever it runs. A writer that was replaced
  may go on publishing in its own store; none of that is ever selected. `take` needs the new writer to hold every committed
  generation under its commitment, so bring them there first (pool, replica, `transfer`).
- **Costs** (3 members on one host, raw/lab.jsonl): a commit 1.3 ms with a small value (one round once the client has decided
  before), 11 ms with 1,100 roots in the value (173 KB, sent to every member); a read 0.35 to 1.9 ms. Values are meant to be
  small: name what you commit, not every file.
- **Never copy a member's `decisions/` directory**, or restore it from a backup, while the member could come back: a member
  that forgot what it promised can break the majority's guarantee. `handoff move` carries it, which keeps one member.
- Membership is fixed: a new set is a new register. All members on one disk share its failures; the guarantee is about
  members, not about devices.

## Replicas: a series kept on a second server

A replica is the same series of captures on another running server that you name. One server writes the series, the replica
only receives. To replicate a single bucket, volume or tree, capture it alone.

```bash
zeros3 replica update -from "$URL" -to "$OTHER" -record shop.json $SERIES    # after each capture, or from cron
zeros3 replica status -from "$URL" -to "$OTHER" -record shop.json $SERIES    # state, what is missing, how old the proof is
zeros3 replica verify -at "$OTHER" $SERIES@3                                 # no other server is asked
```

- **`update`** sends every capture the replica lacks, oldest first, only what it lacks of each, the record last. Older captures stay restorable
  at any moment (`capture restore`), also if it is interrupted; run it again and it goes on. With `-latest` it skips to the newest one, and those
  between can never be sent afterwards.
- **What was sent is read back.** The replica reads and hashes everything that the capture has and the one before does not. With `-record` the client
  keeps which captures were proven, when, and at which store; `oldest_read` in it is the age of the oldest read that the newest proof stands on, because
  shared content was read for an earlier capture. `-full-every 720h` reads everything again when that is too old, `-verify full` at once.
  Damage that comes later is found only by such a full check. `-verify none` believes the replica's index, as `capture send` does.
- **Damage:** the update fails and names the number of chunks. With `-mend` they come again from the source, without a stop of either server.
  Copies that can be read are left alone. This replaces chunks and manifests; it does not replace `protect` or a look at the disk.
- **Refused, never merged:** a replica that has captures the source has not (`ahead`: the source was set back), or others under the same
  number (`diverged`). Decide which side is right, and delete the series (`tree delete`) on the other or start a new one.
- **Removing:** nothing is deleted at the replica because the source pruned it. `-keep N` prunes the replica after the check. Prune the
  source after an update, not before: the replica's newest capture, or an unbroken chain of generations after it, must still be there.
- **`status` compares lists of commitments; it reads no content.** A replica can be `current` and damaged. Watch `proven`, too.
- A replica can feed another one, and becomes the source if the first server is lost: point the writers at it and take captures there. The old
  server must not write the series again. This is asynchronous: what came after the last update is lost. There is no automatic failover.

## Build cache for the go command

One cache on a running server, shared by developers and continuous integration:

```bash
ID=$(zeros3 gocache create -endpoint "$URL")          # or: zeros3 tree import ~/.cache/go-build (offline)
export GOCACHEPROG="zeros3 gocache run -endpoint $URL -tree $ID -job lint"
go vet ./...
```

- Every build that runs to its end, failed ones too, adds the results it used as one generation. An interrupted one adds nothing.
  Parallel builds may use one cache. If the server cannot be reached, the build goes on with the local directory
  (`-dir`), and the next one brings the results along.
- `-job` names a kind of build. What its last run used is fetched ahead, in that order.
- Results no build used for `-trim-days` (5) are dropped by the next commit; the time of use is kept to a day. `-keep N` deletes all but
  the N newest generations, never one a client is using. **Without `-keep` every generation stays**, and with it everything it names;
  space returns with `gc` and `repack`, as for any tree.
- `-gen N` answers from exactly that generation and publishes nothing: a build that can be repeated. `-readonly` uses the head
  and publishes nothing.
- **Who may write is trusted.** The bytes of a result are proven, not that they are the right result of an action. Give untrusted
  builds `-readonly`, or a cache of their own (`tree fork` makes one from any generation, offline). Credentials are the server's, from `AWS_*`.
- Take a generation along as files: `zeros3 tree export -endpoint "$URL" -tar cache.tar $ID`, unpack it and point `GOCACHE` there.
  Bundles, archives and `transfer` work as for any tree. `zeros3 gocache status -tree $ID` shows what a generation offers.
- Downloads are compressed on links below 200 Mbit/s (measured; `-wire-link-mbit` sets it), results that are sent always.

## Package sets: Go modules and Python packages for builds without the internet

A set holds the exact files that jobs' locks name, for go and pip on hosts that may not reach a registry (section 16zj7):

```bash
SET=$(uuidgen)                                                        # any new UUID names the set
zeros3 packages build -store D -only-locked -lock app=go.sum -lock py=requirements.txt $SET "$(go env GOMODCACHE)/cache/download" ./wheelhouse
zeros3 packages export -store D -lock app -out /mnt/offline $SET      # then: GOPROXY=file:///mnt/offline/go GOSUMDB=off go build ./...
zeros3 packages serve -endpoint "$URL" -lock py $SET &                  # pip install --require-hashes -r requirements.txt --index-url http://127.0.0.1:8070/simple/
```

- **A lock is go.sum, or requirements pinned with `==` and `--hash`** (what `pip-compile --generate-hashes` or `uv pip compile --generate-hashes` write). A build
  commits only if every file of every lock of the set is there with that hash; otherwise it lists what is missing and changes nothing. `-plan` lists without trying.
  A requirement under a marker the set lacks (`; sys_platform == "win32"`) is reported as conditional, not missing. The set solves nothing: the lock is the closure.
- **A version never changes.** Other bytes under a version the set has, or two sources that disagree, are refused. `-remove go:PATH@V` and `-unlock NAME` take things out;
  `-prune` drops members no lock names. A build that changes no member and no lock commits nothing.
- Sources: GOMODCACHE or any directory in Go's proxy layout, wheels and `.tar.gz` source distributions anywhere below a directory, a tree, an earlier set. Over `-endpoint`, sync the
  directory into a tree first (`zeros3 tree sync -endpoint "$URL" DIR STAGE`) and build from `tree:STAGE`: then only what changed is read again. `-only-locked` takes from a large cache only what the locks name.
- **Every file is read when it is taken**: SHA-256, the h1 of go.sum recomputed from the zip and go.mod, module paths, a wheel's METADATA against its name. Signatures, the Go checksum database and whether
  anything builds are **not** checked; `zeros3/statement.json` (an in-toto Statement, unsigned) says so. Sign it with your own tooling if a signature is wanted.
- An export or a generation as files needs no ZeroS3: `go/` is a GOPROXY directory, `pypi/simple/` a PEP 503 index with hashes and PEP 658 metadata. `zeros3 packages check DIR` checks such a directory
  by itself, `verify` a generation in the store. `-lock NAME` exports or serves that lock's closure only, as a set of its own with its own root.
- `serve` has no users: it refuses an `-addr` that is not loopback without `-public`; put a proxy with authentication in front of it. It answers `/go/` (module proxy protocol), `/simple/` (HTML, or PEP 691 JSON when asked) and `/files/`, compares every byte with the head
  before the last of a file leaves, and breaks the download off otherwise. Generations are tree generations: retention, bundles, `transfer`, captures and archives carry them.
- **Owners.** Below an owner's prefix (`-endpoint URL/_zeros3/owner/NAME`), `build`, `show`, `verify`, `diff` and `export` work on the owner's sets, a build reads only the owner's trees,
  and a set built there becomes the owner's.

## Action caches for Bazel

One cache on a running server, for Bazel's HTTP remote cache protocol:

```bash
ID=$(zeros3 actions create -endpoint "$URL")
zeros3 actions serve -endpoint "$URL" -tree $ID -listen 127.0.0.1:9092 &   # beside the server, or on the host that builds
bazel build --remote_cache=http://127.0.0.1:9092 //...
```

- A result is published only with every blob it names; a put of one that names a missing blob gets 400 and Bazel goes on. A blob put under another digest gets 400.
  A result is answered once its generation is published; a blob once its chunks are on the server.
- The first result of an action stays. A later one with other outputs is kept out (counted as `ac_kept` in `GET /_zeros3/stats` of the front end); one that differs
  only in execution metadata is the same.
- `-trim-days D` and `-max-mib M` (hourly in `serve`, or once with `zeros3 actions trim`) drop results by last use, with what only they name; a blob that no result
  names stays for D, or an hour with `-max-mib` alone. `-keep N` (16) leaves the N newest generations.
- `-gen N` serves exactly that generation and takes no puts; `-readonly` serves the head. `zeros3 actions verify -tree $ID` reads every blob and walks every closure.
- `-dir` holds puts on their way and chunks seen before (`-cache-mib`, 1024). A front end killed before its next commit loses only blobs it had not published;
  results that need them are refused, not offered.
- **Who may put is trusted:** digests prove bytes and closures, not that a result is right. `serve` has no users; keep it on loopback or behind a proxy.
- **Owners.** `-owner NAME` on every `actions` command works below that owner's prefix: `create` makes the cache the owner's, another owner cannot read it, and a commit
  there finds only content that the owner has had, as a registry's does.

## Container images

One registry on a running server, for docker, containerd, podman, skopeo, crane and other clients of the OCI distribution API:

```bash
ID=$(zeros3 oci create -endpoint "$URL")
zeros3 oci serve -endpoint "$URL" -tree $ID -listen 127.0.0.1:5000 &
docker push 127.0.0.1:5000/team/app:v2
docker pull 127.0.0.1:5000/team/app:v2             # the original, under its digest
docker pull 127.0.0.1:5000/plain/team/app:v2       # uncompressed layers, the same image ID
```

- **Every digest is answered with exactly its bytes.** Layers are kept uncompressed and shared file by file between releases;
  the compressed blob is rebuilt when it is asked for and compared with its digest before its last bytes leave. If the comparison fails, the client sees a download that broke off.
- **`plain/NAME`** has manifests that follow from the originals: other digests, uncompressed layers, the same configuration. Nothing is
  compressed only to be inflated, so prefer it wherever a tag or the image ID is what counts. Signatures and pins of the
  original digest hold for `NAME` only. While the layers of a new push are being converted, `plain/NAME` gives the original.
- **Put a registry on the pulling host.** `oci serve -readonly` there keeps the content it has seen in `-dir` (`-cache-mib`, 2048), and
  a new release costs the link what is new in it. Nothing in that directory is believed without its digest, and it may be deleted.
- A push ends when the blobs are stored as they came. Then `serve` converts the layers one by one, which takes about half a CPU second per MB
  and temporary space of the uncompressed layer in `-dir`. If it is interrupted, the next `serve`, or `zeros3 oci settle`, goes on.
- `-raw-releases N` (1): compressed layers of the newest N tagged releases of each repository are kept as well, so that pulling them costs
  no rebuilding. 0 stores least. Rebuilding makes some 10 to 25 MB of compressed layer a second on four cores.
- Kept as they came: zstd layers, gzip layers whose compressor would need a recipe of more than a tenth of the blob, blobs of 16 KiB and less.
- Without docker: `oci push DIR NAME`, `oci pull NAME:TAG DIR` (OCI image layouts), `oci ls NAME:TAG [PATH]` and `oci cat NAME:TAG PATH`, which
  fetches headers and the file, not the image. `oci verify` rebuilds and compares every blob.
- `oci rm` or a DELETE of the manifest drops an image and what only it needs, `oci prune` whatever no tag leads to. Each change is one generation of the tree and
  `-keep` (1) says how many stay. Space returns with `gc` and `repack`, as for any tree. Bundles, archives and `transfer` work as for any tree.
- **Signatures, SBOMs and other artifacts** (`oras attach`, cosign) are found by the referrers API. They stay as long as their subject, also through
  `oci prune`, and go with it. `oci pull -referrers` writes them into the layout as oras does, `oci push` takes them from one, `oci pull -platform
  linux/arm64` writes one platform with its index beside it, and `oci graph NAME:TAG` lists manifests, blobs, how each is held, and referrers.
- **Users and TLS.** `-auth` asks clients for the store's credential (`docker login -u ACCESS_KEY_ID`, the secret key as password);
  `-tls-cert` and `-tls-key` are those of `zeros3 serve`. With both, any address may be used; without them, an address that is not loopback needs
  `-public`, and then whoever reaches it can read, and without `-readonly` write. Any repository can read the blobs of the others by digest.
  Uploads that were not finished are dropped after a day. Failed logins are not throttled: keep `-auth` registries off untrusted networks.
- **One owner's registry.** `oci create -owner team` makes a tree of the owner, and every `oci` command with `-owner team` works below its prefix: other
  owners do not see it, and nothing tells it which content the store holds for others, so a release sends what the owner has not had before.
- A host that rebuilds an older release keeps the compressed blob within `-cache-mib`; pulling it again, resuming it or two clients at once cost one rebuild.

## Ordered streams

Logs and telemetry that are appended, kept in their order, and read by time or series (`zeros3 append` alone writes one object and keeps no index):

```bash
tail -F app.log | zeros3 stream append -match '^(?P<time>\S+ \S+) \S+ (?P<series>\S+)' - s3://logs/app
zeros3 stream append -time created_at -series repo.name events.json s3://logs/events        # JSON lines
zeros3 stream read -from 2026-12-01T10:00:00Z -to 2026-12-01T10:05:00Z -series api s3://logs/app
zeros3 stream read s3://logs/app > app.log                                                  # every byte, in order
```

- **Order is the order of appending.** Times and series only select. Late and repeated lines stay where they came; a selection has
  them in that order. Times have microseconds; a time without a zone is UTC. Formats without a year (syslog) put December after the
  next January: use a source that writes years, or a stream per year.
- A line that the rule does not match goes on with the record before it (a stack trace). Lines before the first record are in the
  export only. A rule that matches nothing makes a stream without an index, and no error: look at `stream status`.
- The rule and sizes belong to the stream and are given once. `-segment-bytes` (32 MiB) is what retention drops at a time;
  `-block-bytes` (64 KiB) is what a selection reads at least. Smaller blocks read less and make a larger index.
- **One writer at a time.** A second one is refused, and nothing that was refused is in the stream. After a crash, `stream status`
  gives the end of what is durable; go on from there with `-at END`, which refuses if that is not the end. `-acks` prints it as it moves.
  A last line without its newline is not sent.
- `stream pin NAME` keeps what there is now, and prints a digest. Kept elsewhere, it proves every byte that `read -pin NAME -digest D` gives,
  also after the stream grew. Without a digest, blocks are proven against the catalog, and the catalog is trusted.
- `stream retain -before T | -keep-bytes N` drops whole closed segments from the front, never one that a pin holds. By time a segment goes when
  *every* time in it is older, so one line from the future keeps it. The segment that takes appends stays. Space returns with `gc` and `repack`,
  and history kept by versions with `prune`. A read that meets a dropped segment fails and can be started again.
- `stream verify` reads everything and compares; `-repair` makes lost or damaged indexes again (stop the writer first). Reads go on without them, at
  the price of whole segments.
- Reading needs only ranged GETs. A ZeroS3 server also takes many ranges in one request and compresses them for a reader that is far away or gets
  them slowly (`-wire`).

### Consumers: going on where one stopped

```bash
zeros3 stream consume -consumer indexer -o events.log s3://logs/app            # to the end; again later goes on from there
zeros3 stream consume -consumer alerts -series api -hold 24h s3://logs/app | ./alert   # at least once, keeps what it has not taken
zeros3 stream consumers s3://logs/app                                          # places, lag, holds
zeros3 stream release alerts s3://logs/app
```

- A consumer's place is a **receipt**: the stream's id, an offset (the start of a line), what it reads by, and a proof of the bytes before the
  place (the link of the segment's index where whole frames end, and the SHA-256 of the bytes after them). It is kept in the consumer's file
  (`-receipt`, default `FILE.receipt` with `-o`), replaced whole at each acknowledgement, and as `STREAM/consumers/NAME` on the server, which
  only moves forward: a second consumer of one name is stopped. `-no-commit` keeps nothing on the server.
- **What delivery means.** With `-o FILE` each line is in the file once: it is synced before the receipt is written, and cut back to the
  receipt's length when the consumer goes on. To standard output it is at least once: what came after the last acknowledgement comes again.
  Acknowledgements fall at ends of index frames, about every `-every` bytes (4 MiB), and at the end.
- **The receipt goes on in any copy**: after the store's packs went to a remote tier, after a restart, and in a copy restored from a capture,
  an archive or a replica, with `-endpoint` of that server. Before a line after the place is written, the read proves the receipt by what it
  reads anyway; a copy that ends before the place (it lacks what was taken), has other bytes there, or is another stream is refused by name.
- **Retention never waits for a consumer**, as in Kafka. Where it dropped what a consumer had not taken, `consume` fails; `-resync earliest`
  goes on from the start and counts the gap in the receipt; `-fallback s3://BUCKET/STREAM` (`-fallback-endpoint`) reads the missing part from
  another copy, checks that the two meet, and goes on here.
- **Holds.** `-hold D` (up to 720h) keeps the stream from the consumer's segment on for D, renewed as it reads: an empty pin named
  `consumer/NAME/until/TIME`. Retention keeps it while the lease lasts; after that the hold no longer counts, and the next retention step removes
  it. An abandoned consumer keeps nothing for longer than its lease. Builds before DF226 read holds as pins, and keep them for good.

## State kept with its position: consumers of a stream or a change feed

A consumer keeps the latest line of each key of a stream (or the current object of each key of a change feed), and where it
has read to, as one generation of a file tree:

```bash
zeros3 consume run -endpoint URL -tree UUID -key key -id id -time t -time-format unix -delete op=delete s3://logs/events
zeros3 consume run -endpoint URL -tree UUID -hold 24h s3://logs/events     # later runs go on from its place
zeros3 consume run -endpoint URL -tree UUID changes:s3://docs/              # a feed: each key's version, ETag, size
zeros3 consume show -endpoint URL -tree UUID [KEY...]                       # progress, or the entries of keys
zeros3 consume check -endpoint URL -tree UUID                               # replay (a stream) or a snapshot (a feed)
```

- **Three promises, not one.** Reading is at least once: what a run read and did not publish is read again. Applying is idempotent:
  a line counts once for its place, and with `-id` once for its operation ID wherever it is sent again; an event of a feed once for
  its commit and place in it. Publishing is atomic: the state and its place are one generation, made by a transaction that expects
  the last one, so a run that another one passed is refused, and a crash leaves the generation before or the one after.
- The place in a stream is a receipt (`stream consume`, above), kept in the generation, and proven by the read that goes on from it, in
  any copy of the stream, under any name. Generations are published only at places the read proves (ends of index frames).
- The rule is given once, when the tree is made. `-order time` lets a later event time win and leaves a late line out; the default,
  stream order, lets the later line win and counts late ones. A consumer of IDs keeps every ID it applied: that grows with the stream.
- If retention dropped what it had not read (or a fold took a feed's history), it stops; `-resync` notes the gap in progress.json and
  goes on (a stream from its start, a feed from a new snapshot), and `check` of a stream then refuses. `-hold D` keeps the stream from
  the consumer's place as `stream consume -hold` does, under the tree's ID: `stream release UUID` ends it.
- A new consumer of a feed begins with a snapshot of the scope, then follows the feed. Of the whole store (`changes:s3://`) its keys are
  BUCKET/KEY, and generations that transactions published are `/tree/ID` and `/volume/ID`, with the objects of the same commit.
- Capture the stream's bucket and the tree together (`capture create log=s3://BUCKET/STREAM consumer=tree:UUID`), and the consumer goes
  on wherever the capture is restored. A fork of an older generation goes on from that generation's place.
- Everything it uses is also served below an owner's prefix: there the tree becomes the owner's, and other owners see neither.
- Publication rewrites every shard a run changed (`-shards`, 256 by default). Changes spread over all keys touch all shards, and a run
  reads the shards it changes: when most keys change, a new consumer (a snapshot) is cheaper than a feed's consumer.

### State of a stream

A state keeps what a stream says per key, without reading the stream again (`zeros3 stream state`, DF225):

```bash
zeros3 stream state build -kind latest -key repo.name -value type -id id s3://logs/events     # repo -> its last event
zeros3 stream state build -kind window -width 1m -lateness 10s -key type -value size -id id per-minute s3://logs/events
zeros3 stream state get -key torvalds/linux latest s3://logs/events                            # JSON lines
zeros3 stream state get -from 2026-12-01T10:00:00Z -to 2026-12-01T11:00:00Z per-minute s3://logs/events
```

- **What it is.** `latest`: per key the last record in the stream, or with `-order time` the one with the latest event time (the later
  in the stream among equal times); a record whose `-op` field says `delete` wins the same way and hides the key (`get -deleted` shows it).
  `window`: per tumbling window of event time and key, records, numeric values, and their exact decimal sum, least and greatest.
  Every value names the offset of the record that made it. Records are the lines the stream's rule dates.
- **Duplicates.** With `-id`, a record whose id a record before it had (in the whole prefix the state read) changes nothing and is counted.
  That is the only "once": a producer that sends a line twice is covered, a reader of the stream is not.
- **Late records.** By default a late record goes into its window, which is reopened. With `-lateness D` it is counted as late in its
  window instead, when it is more than D older than the latest time before it in the stream; nothing is dropped unseen.
- **Generations.** Each `build` reads only what the stream gained since and commits a generation: its end, the SHA-256 of every byte
  read, the counts. `get -generation N` reads a kept one as it was; `retain -keep N` drops older ones and their runs.
- **Rebuild.** `verify` reads every run and, while the stream still holds the prefix, builds the state again in memory and compares every
  entry. A state does not pin the stream: if retention drops bytes it has not read, `build` refuses, and `-skip-gap` goes on and counts them.
- One builder at a time; a second one fails with a conflict and leaves nothing. Builds may run while the stream is appended to.

## Interval collections: annotations and variant calls read by region

```bash
zeros3 intervals import -create -endpoint URL -layout gtf TREE lab/genes.gtf       # a sorted file, kept byte for byte, by reference
zeros3 intervals query -endpoint URL TREE chr1:1000000-2000000 chrX                # the lines that overlap, as tabix gives them
zeros3 intervals change -endpoint URL -add new.gtf -remove gone.txt -remove-region chr2:5000-6000 TREE
zeros3 intervals export -endpoint URL -out genes.gtf TREE@1                        # the generation's file, byte for byte
zeros3 intervals verify -endpoint URL TREE ; zeros3 intervals diff -endpoint URL TREE@1 2
```

- Coordinates are tabix's: BED from 0, GFF/GTF and VCF from 1 (VCF's END of INFO as htslib reads it), `tsv:SEQ,BEGIN[,END][,0]` for other layouts. A region is
  NAME, NAME:BEGIN or NAME:BEGIN-END from 1, both ends inside. The input must be sorted as for tabix (each contig one run, begins not going down): an unsorted file is refused with its line.
- A collection is a file tree: retention, captures, archives, transfer and owners treat it as one. Retention frees the bytes of removed records only when no
  generation still names their item: the imported file stays while any page refers to it.
- Each generation rewrites the head (0.3-1.3% of the file's size for the lab's files). Changes spread over most pages rewrite most pages' descriptions, though not their bytes.
- Served below an owner's prefix as well. Not done: BAM/CRAM, compressed input (decompress first), GFF3's ##FASTA part, a tabix index of an export.

## Record collections: ordered keys and values with history

A record collection keeps what an application would keep in an embedded key/value store (`zeros3 records`, DF236): keys of 1 to
4096 bytes in byte order, values of 0 to 16 MiB, both kept exactly. Every batch is a generation, and every retained generation can be
read, compared and exported:

```bash
zeros3 records create -note "orders"                                  # prints the collection and its ID
zeros3 records put ID order/0001 '{"status":"paid"}' -if absent
zeros3 records batch ID ops.jsonl -expect 7                           # {"op":"put","key":"k","value":"v"}, delete, check
zeros3 records get ID order/0001 -gen 3                               # the value as it was at generation 3
zeros3 records scan ID -prefix order/ -limit 100 [-after KEY] [-reverse] [-values]
zeros3 records diff ID -gen 3 -to 7                                   # puts, changes and deletes, by key
zeros3 records fork ID -gen 3 ; zeros3 records retain ID -keep 30 ; zeros3 records drop ID [-gen N]
zeros3 records export ID -out f.zrx [-base N] ; zeros3 records import f.zrx [-as-new]
```

- **Batches.** A batch is all of one new generation or nothing: at most 131072 operations and 256 MiB of keys and values, each key
  once. `-if absent|present`, `-if-sha256` and `check` operations are read at the head under the collection's lock; one that fails
  writes nothing (HTTP 412 with the operation). `-expect N` refuses any other head (409). Acknowledged means the generation is named
  and its directory synced. One batch at a time per collection.
- **Reads** take any retained generation (`-gen`, 0: the head) and hold it against deletion while they read. A scan gives at most
  65536 records; its last line `{"next":...}` is the `-after` of the next one.
- **Contents.** `show` prints `contents`, a digest of the records alone: equal records have it equal, in any collection or store,
  whatever their history; `commitment` also covers lineage and note. A diff reads only the nodes in which two generations differ.
- **Storage.** Records share nodes between generations and forks; a value over 1 KiB is cut as an object is, so it shares chunks with
  objects of the same bytes. A sparse batch rewrites the nodes on the paths it touches (a few KiB per key); dense batches cost about
  what they change. Collection, verify, usage, handoff and metadata protection count collections as they count file trees.
- **Export.** A file holds generations with each node and chunk once and checks itself; `-base N` holds only what came after N, and
  imports onto a store whose head is that same generation. `-as-new` makes a new collection that names where it came from.
- Below an owner's prefix (DF239) every operation works on the owner's collections: `list` shows only those, `create`, `fork` and
  `import` make the owner's, and an import there must hold all that it names (export with base 0): nothing is taken from the store by digest.
- A capture takes a collection as a member (`found=records:ID`): its head at the capture's instant, kept from `retain` while a capture
  names it and from deletion while a capsule does, checked by `capture verify`, and restored as `found.records`, the export file that
  `records import` reads. `diff`, `fork`, `apply`, `revert`, `send` and workspaces refuse such a series, naming the member.
- **Archives** (DF243) hold generations of collections as roots: `archive create -records ID[@GEN|@all]`, and `-all`, which takes every
  generation of every collection. Values are content (each chunk once, shared with objects and files of the same bytes), the nodes
  and the root are records, and the catalog lists every record (`rec` lines), so `zs3archive.py ls|cat|extract` reads them without
  this program. Import gives each generation its commitment back. `capture archive`, `owner archive`, `export -all` below an
  owner's prefix (the owner's collections only), `owner delete -archived` and recovery plans (`zeros3 recovery`) include them.
  Such an archive has the feature `records`, which older builds and readers refuse. `archive import -endpoint` gives a running
  server each collection as one export file of its archived generations, which its records import checks whole; generations it
  holds already are present, and a head that went on elsewhere is refused.
- Not yet: transactions over several roots do not take collections, so neither do a capture's `revert`, `apply` or workspaces.
- The first collection marks the store with `records`, which older builds refuse. HTTP: `/_zeros3/v1/records/` (list, create, show,
  get, scan, batch, diff, fork, retain, delete, export, import).

## Snapshots and multipart roots

Snapshots and active multipart uploads are reachability roots.

Deleting a snapshot removes the snapshot root, not payload immediately. If you
want the resulting unused data reclaimed, follow snapshot deletion with the
appropriate history/GC/repack workflow.

Aborted multipart uploads (and replaced parts) can leave dead direct packs.
Ordinary GC removes a pack when none of its records is live; a pack that is
only partly live is reclaimed by `repack`. Medium-object packs (objects from
256 KiB) make this more visible than before: many small packs add about 75 us
each to server start-up, and `compact` or `repack` merges them.

## macOS and FreeBSD

`GOOS=darwin GOARCH=arm64 go build -o zeros3 zeros3.go` and `GOOS=freebsd` build the same program, server and client. Stores are
the same on every system and can be moved between them. FreeBSD 14.5 on amd64 was tested; macOS is compiled but was not run.

- `mount` needs Linux and is refused. `tree sync`, `tree export`, checkpoints, images and `serve -nbd` do not.
- Extended attributes of files are not read, and an export counts them as left out. Trees keep the ones they have.
- A sealed journal keeps its full length where the file system cannot free part of a file: on macOS, and on FreeBSD's UFS, but
  not on its ZFS. The disk cache for remote packs then starts over when it is full.
- Two names that differ only in case, or in the form of an accented letter, are one name on most Macs. An export or restore that
  has both ends in an error and publishes nothing.
- An update of a directory (`checkpoint restore -update`, `tree export -update`) takes two renames there. If it is cut
  between them the directory is missing, and its old state is beside it as `.zeros3-restore-NAME-N.old`; the next restore puts it back first.

## Monitoring

ZeroS3 currently exposes CLI/JSON operational state rather than a metrics
daemon.

Use:

- `stats -json` for storage accounting;
- `doctor -json` for lifecycle and integrity information;
- `verify` for explicit validation;
- normal system/process tooling for CPU, memory, disk, and I/O.

There is no built-in Prometheus endpoint in the current feature set.

## Incident response

For unexplained read failures or suspected storage damage:

1. avoid destructive maintenance;
2. preserve logs and, if possible, a filesystem snapshot or copy;
3. stop the server if physical storage is unstable;
4. run structural `verify`;
5. run `verify -deep` when feasible;
6. identify another physical copy, peer, or bundle containing the required
   logical digest;
7. repair or restore;
8. verify again before returning to destructive maintenance.

## Tested recovery boundary

The test suite covers deterministic crash injection across many publication
boundaries, process restart during multipart work, real abrupt termination on
selected ingest/import paths, retry convergence, and corruption/truncation
handling for several persistent formats.

It does not claim comprehensive coverage of hardware power loss, faulty
controller caches, kernel/filesystem corruption, or simultaneous loss of
several devices.

Backups should account for those limits.

## Maintenance summary

| Goal | Command or primitive | Notes |
|---|---|---|
| structural check | `verify` | read-only |
| full content rehash | `verify -deep` | more expensive |
| lifecycle diagnostic | `doctor` | read-only |
| estimate dead data | `gc` | dry-run |
| delete unreachable content | `gc -apply` | exclusive |
| reclaim partly-dead packs | `repack`, then `-apply` | exclusive |
| pack loose content | `compact` | exclusive |
| retire old history | `versions prune`, then `-apply` | exclusive |
| let objects, versions and uploads expire | `lifecycle plan`, then `lifecycle put` | online; by any S3 client, too |
| capture namespace state | `snapshot create` | online |
| capture an application of several parts | `capture take` | online; one instant; `send`, `archive`, `restore` |
| portable full backup | snapshot + `.zs3b` | self-contained; online with `-endpoint` |
| files out of a backup | `bundle extract`, `bundle cat` | no store needed |
| move or keep one owner's prefix with its versions | `archive create -scope`, `archive import` | exact; online source; `-plan` for an inventory |
| bring any of these back while serving | `archive import -endpoint`, `bundle import -endpoint`, `owner restore -endpoint` | exact; sends what is missing |
| long-term copy of many roots | `archive create` | one self-describing tar; also `-endpoint`, `-base` |
| incremental snapshot transfer | `.zs3d` | exact base required |
| repair live content | `repair` | explicit peer |
| repair damaged packs | `serve`, `/_zeros3/v1/repair` | online; exact, from sets or other copies |
| inspect physical tiers | `tier status` | physical placement |
| converge tier policy | `tier rebalance` | dry-run first |

## Security

Current deployment security is intentionally narrow: SigV4, one static
credential pair, optional TLS, and content-integrity verification.

ZeroS3 does not currently provide IAM/STS, per-user authorization, bucket
policies/ACLs, KMS-backed encryption, or multi-tenant isolation. Owners (above) separate projects that trust each other.

See [../SECURITY.md](../SECURITY.md) for the security policy and reporting
process.

## Related documentation

| Document | Purpose |
|---|---|
| [../README.md](../README.md) | quick start |
| [../STATUS.md](../STATUS.md) | maturity and format versions |
| [../S3_COMPAT.md](../S3_COMPAT.md) | exact S3 behavior |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | storage model |
| [ZEROS3_PROTOCOL.md](./ZEROS3_PROTOCOL.md) | content-native protocol |
| [../BUNDLE_FORMAT.md](../BUNDLE_FORMAT.md) | full and delta bundle formats |