# DF158: a portable archive for many roots

Contributor slot 3 to DF159, which integrates and runs the gates. Pin research/next 16ab8f1f (engine 3a9ca639).
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" E1/D1/D6/P8/R10 is in no branch; DF119, DF140, DF141, DF151 and the current source were used.
**Outcome: `zeros3 archive` keeps any number of snapshots, volume generations and file tree generations in one file that can be read without a
store and without ZeroS3. No store format changed, no store feature was added.**

## What was built (zeros3.go, section 15n)
1. **A plain tar** that explains itself: README.txt (the normative format), a reader in standard Python, a JSON catalog, then the content in standard `.lzma` or
   `.gz` files. The engine's LZRC stream turned out to be an LZMA stream without its first byte, so `xz` and Python read the blocks.
2. **One record set.** Every chunk, map node and manifest once for all roots. Descriptors are rebuilt from the catalog and checked by digest.
3. **Order.** Content is numbered by path, place in the file, version, from metadata alone; a 4 MiB block then holds the versions of one place.
4. **Closure is checked by planning again.** The planner that writes from a store also runs on the archive: verification compares records and catalog, so
   nothing is missing or extra. Store, archive and importing store give the same archive bytes.
5. **Bases.** `-base` leaves out what named archives (by SHA-256 ID) hold; nothing opens without all of them. `-from` makes a subset, a merge or a self-contained file.
6. **Use.** list, cat, extract in place; import with IDs, manifests and commitments unchanged, all content durable before the first root; streaming from a running
   server; `repair` from damaged copies, byte for byte.

## Results
**Second held-out set** (code/HOLDOUT.md, plan and engine fixed before its fetch; two rounds, every restored root compared with its source; raw/holdout2.md), MB:

| 3 or 4 releases each | archive | archive gzip | bundles | restic | git bundle | tar.zst -19 long | tar.xz -9 |
|---|---|---|---|---|---|---|---|
| lxml wheels | 9.25 | 15.93 | 16.41 | 18.01 | 12.80 | 7.27 | 6.56 |
| Twisted, file tree | 3.81 | 7.15 | 8.52 | 9.43 | 4.11 | 2.82 | 2.77 |
| Twisted, ext4 volume | 3.70 | 7.72 | 14.43 | 14.90 | | 2.89 | 2.82 |
| SQLAlchemy | 9.16 | 29.19 | 35.48 | 35.82 | 10.12 | 6.07 | 5.69 |

- All of it in one store: one archive 24.5 MB, its 15 bundles 74.8 (raw/mixed.txt). In two steps 21.9 + 12.7 MB; merged, the same bytes as in one step.
- Restore everything, s: archive 0.9-2.2, bundles 0.2-0.7, restic 1.7-4.1, tar.xz 0.3-0.6 (unchecked). Last version only: 0.2-0.6 against 0.06-0.2 for bundles.
- One small file reads 0.5-1.0 MB (bundles 11-32, restic 0.2). The Python reader restores the last version in 0.2-0.5 s.
- Writing costs 8-25 CPU s, bundles 0.6-2.2, tar.xz 21-104. gzip archives cost about what bundles do.
- Cold storage, **model only** (raw/coldmodel.md): one file is 3 ranged requests, listing 2.

**Expectations missed.** First set (raw/holdout1.md): 69% above tar.xz on wheels, about 100 and 110% on trees and volumes. That led to 3 and to 4 MiB blocks, which
cut the second set by 21-46% against the first engine. Second set: SQLAlchemy is 61% above tar.xz (bound 60%), a small file reads 11-14% of these small archives (bound 10%).

## Tried and not kept
Ordering by file extension (up to 4% larger or level); a three times deeper match search (1-2% smaller, up to twice the time).

## Limits
- Compressed inputs gain nothing (51.34 against 51.29 MB of bundles). A restore of one version reads most blocks of files that changed.
- 100 000 objects of 1.8 KB (raw/scale.txt): create 27 s and 634 MB of memory, import 4 s; opening one file rebuilds its snapshot's descriptor, 0.8 s. Memory grows with metadata, not content.
- No redundancy inside: a damaged block loses up to 4 MiB of content. Two copies can repair each other.
- Bucket version history, multipart uploads, journal, tier and protection state are not archived; take a snapshot. Archives with bases are not written online.
- Imports publish roots one by one: an interruption leaves whole roots, and a rerun adds the rest. Cuts are at hooks; power loss and the free-space refusal were not tested.
- Archives hold content in the clear, and their IDs prove integrity, not origin.

## For DF159
- Taken: command `archive`, first file bytes `zeros3-a`, export format and discovery kind `archive`. No envelope magic, store feature or kind byte.
- Outside 15n: `bundleImporter.publish` is split into `settle` and `publishImportedSnapshot`, `manifest` into `manifestRecord`; `bundleView` has lazy snapshots (`snap`);
  `snapshotEdits` is shared with delta bundles. A new typed root kind needs a case in `archivePinned.open`, `archivePlanner.roots` and `archiveMissing`.
- A change to manifests, map nodes or LZRC output changes archive bytes, not readability; a new manifest encoding must keep `readBundleManifest` and `archiveEntry` working.
- Regenerate the source map and `rgProducerSource` on the combined tree; no producer sum changed. Times of the 7 new tests: raw/tests.txt.
