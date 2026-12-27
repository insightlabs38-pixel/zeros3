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
LAB_TABLE

## Proof (raw/tests.txt, raw/defects.txt)
TESTS_LINE

## Limits
- Written slices are read back from the page cache, as the staged copy was: a device that loses an acknowledged write is found by the next check.
- A slice is 16 KiB but the kernel's page cache here dirties large folios: `write_bytes` is 2.1 MB per region touched (34.6 MB on the pin).
- Remote objects are counted (HEAD, size), not read: their bytes are proven by every read, as before. A body that no local file names
  (a sidecar lost after the last generation) is not found: the bucket would have to be listed, and bundles name no pack.
- Sidecars have no checksum of their own: a change that still validates (a case flip in a JSON key) is damage only against the generation.
- The DF38 fence knows a directory by device and inode: a store rebuilt into a new directory on the same file system can get the lost one's inode
  number back (seen in a test with `rm -rf`), and then collects as the owner. Pre-existing; the test moves the lost directory aside.

## For DF235
HANDOFF
