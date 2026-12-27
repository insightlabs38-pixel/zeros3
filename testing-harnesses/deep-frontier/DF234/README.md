# DF234: archives on offline media sets, a catalog on every medium, selective and delayed recall; bucket settings that travel

Contributor slot 3 of DF232-DF235. Pin research/next 7db1c913 (engine e68faa8b). Candidate ac3c3b61: zeros3.go 76c193c9, zeros3_df234_test.go dd22b71c,
lab zeros3_df234_lab_test.go 7da20955 (tag df234lab). MB = 10^6 bytes.

## Selection (adaptive)
On the pin an archive (DF158) is one tar; `archive protect -to` (DF201) cuts any file into K+M pieces whose data pieces are runs of it,
but no piece says what it holds and every use rebuilds the whole file from K. Bundles hold one root each; histories carry versions,
and their bucket's versioning and rules only when taken live (DF230). Compared: a recall tier for S3 objects over remote packs (it
is DF241's lifecycle transitions), and archives split by size per root (no redundancy; shared extents go to every split). Selected:
**media sets** of an archive, plus the supplementary item.

## What was built (zeros3.go section 15n3; OPERATIONS "Media sets", "Settings")
- `archive media -k K -m M -to DIR...` writes NAME.mNN.tar per directory: README, medium.json (set = SHA-256 of the archive file, archive
  ID, geometry, required formats, features and codecs, which data media hold each root), bootstrap.bin (every byte of the archive outside
  its content blocks: header, record list, catalog, native metadata, index), zs3recover.py, the **unchanged** recovery piece, slices.bin.
- Every read command takes media (any subset) and recall directories: one medium lists the archive and plans any root; content is read
  from its column or decoded from K others, slice by slice, each proven by slices.bin; otherwise `errMediaMissing` names the medium
  and the alternatives. `archive repair -out F MEDIA...` gives the archive file back byte for byte. Medium files begin `zeros3-m`.
- `archive recall -job DIR ROOT... MEDIUM...`: the plan (slices per column) is written once; each run stages, in medium order, what the
  media given now hold, proves it, fsyncs, then counts it (done-NN.bin); a cut run continues. `-lost N` rebuilds N's needed rows from K
  others, chosen staged, then given, then wanted, then data first. `-plan` reports extents (gaps < seek x rate joined) and a modelled
  time (tape 90 s mount, 50 s locate, 300 MB/s; disk; or given). The job dir then is a source; `archive import DIR` takes its roots.
- **Supplementary**: history roots of whole buckets carry `versioning` and `lifecycle` in archive.json (feature `settings` only when one
  is set, so older readers refuse instead of importing a bucket that behaves otherwise; empty settings stay old-readable). Offline and
  online imports and `-from` merges apply/keep them; prefixes carry none. Owner checkpoints keep them per bucket; attach (also after an
  owner archive is restored elsewhere) gives them back behind the owner's fence. Snapshot, volume and tree **bundles hold no bucket**:
  there is no setting for them to carry; a bucket with its settings travels as a scope or owner archive.

## Results (raw/lab.txt: 5 commits of this repository: 5 snapshots, 5 volume and 5 tree generations, 22.9 MB gzip archive; store removed)
| restore volume generation 5 (16.4 MB stored) | first result (catalog) | verified | bytes read |
|---|---|---|---|
| archive file (3 interleaved rounds) | 2.7-3.6 ms | 334-360 ms | 16.39 MB |
| media, all six | 4.1-4.8 ms | 361-389 ms | 16.41 MB |
| media, medium 1 missing | 3.9-5.2 ms | 384-420 ms | 31.31 MB (rows decoded) |
| recall job alone (staged 16.41 MB of 22.9) | 5.0 ms | 376 ms | 16.41 MB |
| whole file rebuilt first (DF201 path) | after 97 ms | | 22.89 MB, then the root |
- Space: 6 media 37.66 MB = 1.645x the archive (1.5x parity, bootstrap 179 KB = 0.78% per medium, slice digests 268 KB per medium at 4 KiB
  slices; bounded at 1.5 MiB per medium for any size). Writing the media: 325 ms (verification and one extra hash pass of the archive).
- Model (not a device): tape recall of that generation 420 s over 3 media vs 560 s for the whole archive from 4; disk 0.1 vs 0.2 s.
  The archive's record order (by key/path, then version, for compression) spreads a root over consecutive columns: here 3 of 4.
- Old readers (raw/cli.txt): the pin's `archive repair` and the medium's zs3recover.py rebuild the identical file from 4 extracted pieces;
  the pin refuses a medium (magic) and a settings archive ("needs features ... settings").

## Tests (raw/tests.txt)
TestDF234Media (all, any 4 of 6, each alone with refusals, repair, old pieces, two sets, unknown feature), Recall (plan, cut run,
any order, -lost rebuild, job alone gives only its root, import, damaged staged slice refused), Settings, OwnerSettings, FuzzDF234Medium
(90 s), race on Media and Recall. 35 tests of changed invariants in normal and retire-all lanes. **No validate.sh gate was run** (assignment).

## Limits
- One recall per set; a set with -base needs its bases' media or files. Staged slices are proven when staged and when read, not re-checked
  by later runs. Physical handling, labels and the media's retention are the operator's; the model's numbers are assumptions.
- Media-aware record order (one root per medium) is not done: the archive layout is unchanged so pieces stay DF201's (IDEAS).
- Older builds attach an owner without its settings (owner records have no features to fence).

## Handoff to DF235
- Taken: section 15n3, commands `archive media`, `archive recall`, medium files (`zeros3-m` magic, format zeros3-medium 1), archive feature
  `settings`, archiveRoot `versioning`/`lifecycle`, ownRow `versioning`/`lifecycle`, bundleSrc (bundleFile.f), errMediaMissing.
- Changed shared code: protectFile (protectFileWrapped, piece offsets), openBundles (media and recall dirs), verifyArchives (count of files),
  describe/loadScope/scopesAfterImport (settings), KeepVersions/SetLifecycle/ownFenced (attaching variants), ownCheckpoint, ownAttach,
  `archive import` (job roots), Python reader feature list, docs OPERATIONS, srcmap.py row. Regenerated: source map (toc_check PASS).
  Not regenerated: producer source sums, test costs (raw/tests.txt has times). DF235's recovery plan can compare these settings.
