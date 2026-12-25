# DF184: owners, or whose is what in one store

Contributor slot 1 to DF187, which integrates and runs the gates. Pin research/next a0aeb32a (DF180-DF183, engine dcbaf793). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; F51, F50, DF121, 142, 158, 163, 179, 180, 182, 183 and the source were used, and as specifications S3's bucket namespaces,
RGW's tenants and accounts (resources belong to an account by record, and what predates them to an empty tenant), RADOS pools with quotas, and CephFS subvolume groups.

## What was missing (cost map)
- **A store cannot say whose a volume, tree, series or snapshot is.** They have IDs only; F51 counted owners by bucket and put all typed roots into one. Taking a project out was five commands and a list that nobody keeps.
- Separate stores do it by directory. For 22 real owners they take 1.37 times the disk and 8 times the memory (below), and share nothing.
- Where to keep it: a record per owner as a small file tree costs 0.6 to 1.4 ms and 600 bytes for a change with 10 to 30 000 roots; one JSON file costs 26 ms and 1.5 MB at 30 000. A journal record would tie it to the
  store's format, an owner in each root would change commitments. So: trees, no new format.

## What was built (zeros3.go, section 16zn; ARCHITECTURE and OPERATIONS "Owners", PROTOCOL "Owners")
1. **`zeros3 owner`**: create, adopt, release, rename, list, show. A root has one owner or none. Buckets are meant by name and creation time, so one made again under the name is nobody's. Snapshots of owned
   buckets and forks of owned volumes and trees follow; the row is durable first. Nothing is inferred from names.
2. **One owner's view**: any client with the endpoint `URL/_zeros3/owner/NAME`. The prefix is in the signed path. S3, volumes, snapshots, captures, compose, append, streams and exports see and make that owner's roots only. All other native operations
   answer 501, first of all those that take or tell digests; `sync` then sends whole objects.
3. **checkpoint, detach, attach, archive, restore, delete.** A detached owner is immutable roots and free bucket names. It comes back, here or in another store, with bytes, version IDs, times and generations. Writes to buckets under way are refused where
   commits are ordered, also after a crash. `delete` says what is in the way, and with `-archived` proves first that the file holds all of it.
4. **Fixed, a defect of the pin:** a commit group whose frames do not fit into one publication unit (256 KiB) failed whole. `DeleteObjects` with 1000 keys of 700 bytes deleted nothing, and would have failed commits of others in its group. It is now
   committed in halves. The lab found it: a detach of 1600 objects failed.

## Results (code/PLAN.md, written before; raw/stores.jsonl, memory.txt, scale.jsonl, put.jsonl)
22 owners: 11 Go modules, two teams each with three of four consecutive releases, in a bucket, a tree and a volume.

| | 22 stores | one store, 22 owners | bound |
|---|---|---|---|
| on disk after gc and compact | 49.1 MB | **36.0 MB**; without owners 35.7 | own/one 1.37 (1.3); **with/without 1.008 (1.005) missed** |
| idle servers, anonymous memory | 158 MB | 19 MB | 8.2 (5) |
| one of two teams removed, gc + repack | 1.5 / 4.9 MB back | 1.2 / 2.0 MB | others equal, all four times |
| the other team too | 1.5 / 5.5 MB | 2.3 / 5.8 MB | |

- **Detach and attach**: 8 to 55 ms and 2 to 11 ms (22 to 1680 objects), every object, version ID, time and generation equal. x/text: 26 ms, by archive and import 2.1 s (0.1 was the bound).
- **2000 owners, 10 000 roots**: loaded in 117-144 ms (250), `show` 0.2-0.4 ms, the owner of a root 0.7-1.1 us (2). **10 000 trees and no owner: 9 to 14 ms once at the server's start (5), missed**, a directory listing.
- **A snapshot of an owned bucket takes 2.3 times as long** (2.1 against 0.94 ms; 2.5): one more durable commit.
- Plain PUTs in a store with owners against the pin: 0.91 alone, 0.96 with 16 clients; lookups 1.00 (A/A 1.04, 0.98, 1.01). No cost, and no gain claimed.
- The 0.3 MB more on disk are 13 KB per owner: a directory and a file for each kept generation of the record.

**Two owners share by default**, so removing one of a pair frees less than its own store would (2.0 of 4.9 MB for grpc). That is the price of 1.37. What it frees is DF185's question, how it is laid out F51's patch 0003.

## Limits
- **No access control.** One credential reaches everything without the prefix. Ownership is looked up when a request begins, so a bucket replaced in that moment is not noticed.
- Not in an owner that was detached or archived: older versions of objects and open uploads (`detach` refuses or drops them, `archive` of an attached one does not mention them). Online restore: none, as for `archive import`.
- Below the prefix there is no `replicate`, `fork`, `snapshot restore`, `transfer`, `gocache` or `repair`. Imports and transfers give no owner.
- One owner operation at a time: a snapshot of an owned bucket waits while another owner is detached. Bucket names stay the store's: two owners cannot both have `docs`.
- Builds before DF184 serve such stores, verify and collect them (raw/cli.txt), but make snapshots without owner, and do not refuse writes to a half detached bucket. Cuts are at hooks; power loss was not tested.

## Checks and handoff
Tests: raw/tests.txt (both storage modes, race detector). Planted defects: all 28 caught at the end, one of them after a test was added (raw/defects.txt). Real processes, clients and the pin's build: code/cli.sh, raw/cli.txt. No gate was run.
The table and the PUTs are of engine ea520347; the candidate 232f2b35 differs in one log line.
- **Taken:** section 16zn, command `owner`, `/_zeros3/v1/owner`, path prefix `/_zeros3/owner/`, discovery `owners` and `owner`, tree IDs of UUID version 8 with `7a336f77`, S3 error `BucketAlreadyExists`. No store feature, format or root kind.
- **DF185 (accounting):** `ownerOf(kind, id)` is the owner of a root, `ownRows(o, kind)` its rows, `Owners`/`OwnerShow` the reports; `mine` in `ownDelete` maps roots back.
- **DF186 (policy):** `ownScope(r)` is the owner of a request, `ownerOf("bucket", name)` that of a write. Other files in the record tree are kept, so a policy can be `policy.json` beside `owner.json`, changed with `ownCommit`'s commit.
- **DF187 (portable, integration):** `ownArchive` names an owner's generations, `ownRestore` and `ownIn` work on opened archives. A native path that should work in a view goes into `ownerOps` with a check in `ownAdmit`; `TestDF184View` tries every path in the source, so a new one is refused until then.
- Changed elsewhere: `runRootCommits` reports a group that is too large and `runRootGroup` halves it; clients that need no delta sync ask `discoverZeroS3`; `deleteSnapshot` asks `ownNeeds`; `CaptureTake` chooses its snapshots' IDs before the instant is stored.
- **Source map lines and producer stamp are not regenerated**; srcmap.py has the row for 16zn.
