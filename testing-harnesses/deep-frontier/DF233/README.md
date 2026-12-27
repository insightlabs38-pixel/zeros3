# DF233: packs repaired where they are, and stores with a remote mended too

Contributor slot 2 of DF232-DF235; DF235 integrates and runs the gates. Pin research/next 7db1c913 (DF228-DF231). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. **One host, a directory per "device": nothing here is a device failure.**
Read: sections 16j (sets), 16j2/16j3 (generations, mending, DF156/DF201), 16k (online repair, DF157), 13g (remote bodies, DF22/DF38);
DF201 and DF203 reports; DRBoost (FAST26: rebuild the sub-chunks a read needs, not whole chunks), LESS (FAST26: bytes read against seeks
in single-block repair), Ceph PG states (degraded vs unfound vs inactive: the three answers below follow them).

## What was missing (cost map on the pin)
- **Any damage rebuilt the whole pack.** One bad 4 KiB of a 34.5 MB pack: three full reads (proof, slices, proof of the stage), the whole pack
  staged, fsynced and renamed: 34.5 MB written, 34.5 MB of free space needed (refused below the floor), every cached descriptor dropped.
- **Stores with a remote had no metadata protection** (DF201 limit, DF203 "not supported"): `REMOTE.json`, a sidecar or a stub refused the
  generation, so one bad sector in a stub's index or a sidecar left that body unreadable, with no way back but a managed backup.
- Weighed and not built: repair ordered or skipped by live closure (GC retires dead packs anyway); degraded reads of remote bodies from
  local columns (offloaded packs keep none: a placement change, DF232's domain); a first range repair before the full one (with (1) the full
  repair is one read of the pack, 70-250 ms here: nothing left for it to win).

## What was built (zeros3.go 16j, 16k, 16j2/16j3, 13g; no format, feature or flag but `-remote`)
1. **Repair in place** (`protMendInPlace`, offline `protect repair` and the server's worker): every slice of the pack is read once and checked
   against its sealed digest; failed ones come from another column or are decoded (reconstructable); the pack with them in place must prove
   its id as a whole (verified); only then, under the hold a rename takes (retirement, offload), are the failed slices written over the same
   inode, fsynced and read back to their digests (durable). A sound slice is never written. Staged as before: lost packs, files longer than the
   pack, damage over 64 MiB, unknown digests. Report: `written_in_place_bytes`, `repairs_staged`; worker `written_bytes` is what it wrote.
2. **The worker's repair is its check**: with a set, the in-place read replaces the separate proof read (sound: nothing written, "sound").
3. **Stores with a remote** get generations: `REMOTE.json`, `REMOTE-MANAGED.json`, live and retired sidecars and stubs (sparse) are covered.
   Stubs judge themselves by header, index and footer (their id) and the read index their sidecar names; sidecars by validity and id. Lost
   stubs and sidecars are put back offline (a sidecar not where a retired one is); a lost owner's fence is listed, never put back. A server
   that mends a sidecar or stub registers the body again. A store rebuilt from domains reads its bodies; its fence keeps `remote collect` off.
4. **Three answers** (`metadata_files.remote`, server `metadata.remote`): local damage is mended or `unrepaired`; then the bucket is asked
   (HEAD) about the bodies those files name: `missing` (no such object, or another size), `unavailable` (refused or no answer: nothing
   concluded, nothing changed; after the first, no other key is asked). `protect check|repair -remote` asks about every body.

## Lab (code/lab.sh, code/summary.py; raw/lab.jsonl, raw/lab_summary.txt), pin vs this engine, interleaved with A/A, 3 rounds
Go 1.27.5's src as 12,039 objects, compacted into 64 MiB packs (largest 34.5 MB stored), local sets (k 16, m 2). One pack damaged, then one repair.
Medians, pin / this engine (A/A within 9%; every pack exact after every repair; the engine is the frozen candidate f0350057):

| repair of | wall ms | CPU ms | read (rchar) MB | written (wchar) | staged | page-cache writeback |
|---|---|---|---|---|---|---|
| offline, one 4 KiB | 145 / **101** | 134 / 111 | 110.6 / 75.8 | 34.5 MB / **33 KB** | 34.5 MB / **0** | 34.6 / 2.1 MB |
| offline, eight 4 KiB | 143 / **88** | 124 / 92 | 113.1 / 78.6 | 34.5 MB / 193 KB | 34.5 MB / 0 | 34.6 / 8.9 MB |
| offline, a 1 MiB run | 187 / **126** | 180 / 138 | 128.1 / 94.2 | 34.5 MB / 1.06 MB | 34.5 MB / 0 | 34.6 / 2.1 MB |
| offline, the footer | 134 / **70** | 118 / 76 | 75.2 / 40.3 | 34.5 MB / 8 KB | 34.5 MB / 0 | 34.6 / 0.05 MB |
| online, one 4 KiB | 366 / **171** | 169 / 91 | 108.9 / **38.8** | 34.5 MB / 33 KB | 34.5 MB / 0 | 34.6 / 2.1 MB |
| online, eight 4 KiB | 334 / **195** | 148 / 99 | 111.3 / 41.7 | 34.5 MB / 193 KB | 34.5 MB / 0 | 34.6 / 8.9 MB |
| online, a 1 MiB run | 403 / **242** | 189 / 132 | 126.3 / 57.3 | 34.5 MB / 1.06 MB | 34.5 MB / 0 | 34.6 / 2.1 MB |

- Online the worker no longer reads the pack before repairing it (2): 1.1 reads of the pack against 3.2. Offline `protect repair` still checks first.
- A reader of other objects beside the online repair: p99 0.1 ms in both, max 3-5 ms in both (`online-reads`); the pack's descriptor stays.
- Writeback counts the 2 MiB folios this kernel dirties for a 16 KiB slice; offline `footer` writes back 49 KB because the file's tail folio is small.

## Proof (raw/tests.txt, raw/defects.txt)
73 tests (82 with subtests) in normal (54 s) and retire-all (102 s), all pass; race on the 6 that share state, clean; 60 s of each fuzz target.
TestDF233InPlace: header, index and footer, middle, a burst over two columns, scattered bytes, a cut file, exactly the damaged slices written,
same inode; a sound pack untouched; damage the set does not outweigh and a slice that only its digest vouches for write nothing; staged beyond the
bound and for a grown file; domain mode. DF157's hook tests in both modes: reads beside the write, retirement between proof and write, crashes
before and after a slice. TestDF233RemoteMetadata (damage and loss of stubs in every part, sidecars, REMOTE.json, the fence; holes kept; every body
read after), RemoteAnswers (present, refused, no answer, another size, none, `-remote`), RemoteServing, RemoteRestore. Planted defects: 14 of 17 caught.

## Limits
- Written slices are read back from the page cache, as the staged copy was: a device that loses an acknowledged write is found by the next check.
- Remote objects are counted (HEAD, size), not read: their bytes are proven by every read, as before. A body that no local file names
  (a sidecar lost after the last generation) is not found: the bucket would have to be listed, and bundles name no pack.
- Sidecars have no checksum of their own: a change that still validates (a case flip in a JSON key) is damage only against the generation.
- The DF38 fence knows a directory by device and inode: a store rebuilt into a new directory on the same file system can get the lost one's inode
  number back (seen in a test with `rm -rf`), and then collects as the owner. Pre-existing; the test moves the lost directory aside.

## For DF235
- **Taken:** 16j `protMendInPlace`, `protFixView`, `errProtNotInPlace`, `protInPlaceMax`, hooks `mend-pack-*`; `protRepairPack` gains
  `inPlace` and `stage`; report fields `written_in_place_bytes`, `repairs_staged`. 16k `repairPack` (set first), `fromSet` (`sound`), `healHold`.
  16j2/16j3 `protMetaClass` (REMOTE.json, REMOTE-MANAGED.json, sidecars), `protCapture.remote` (stubs by magic), `mendJudgeAt`/`mendJudgePack`,
  `mender.absent` cases, `mendReport.Remote`, `askRemote`, `storeSidecars`, `MendStatus.Remote`, `protRepairOptions.Remote`, `protectCheckFiles(..., remote)`,
  flag `protect check|repair -remote`. 13g `registerRemoteBodies`. `errProtMetaRemote` is gone; `metadata.unsupported` is no longer set.
- No new section: no srcmap.py row. Regenerate the source map and producer sums (TestDF45ProducerIdentity fails until then) and add the costs
  in raw/tests.txt. Changed assertions: DF157's three hook tests (now both modes), TestDF156DamageAndRefusals (a remote is covered).
- **DF232:** in-place repair needs the data columns' slice digests (`r.sums[j]`) and stages without them; a new set shape keeps it if it keeps
  those. The generation now also holds stubs (their non-hole bytes: header, read index, index, footer) and sidecars of a remote store.
  **DF234:** nothing shared. **DF235:** a remote store rebuilt from its domains reads its bodies and cannot collect (TestDF233RemoteRestore);
  the fence's inode limit above. Docs: OPERATIONS (protect repair, online repair, files outside packs, rebuilding), ARCHITECTURE, STATUS.
