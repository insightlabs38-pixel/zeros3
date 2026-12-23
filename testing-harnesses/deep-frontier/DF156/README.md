# DF156: a store rebuilt from its protection domains alone

Protection sets (DF141) bring back packs, but only into a store that still has its journal, snapshots and other roots. With domains, every
`protect sync` and maintenance pass now also publishes a **metadata generation** there: all other authoritative files of one moment. If the store
directory is lost, `zeros3 protect restore -domain ... DEST` rebuilds it, with up to m domains missing, and needs no file of the lost store. Engine
section 16j2; contract in docs/OPERATIONS.md ("Rebuilding a store from its domains"), class table in docs/ARCHITECTURE.md ("Metadata generations").

**How it works.** Files are cut into 64 KiB pieces named by SHA-256, in ordinary packs, coded by DF141's encoder. Its size rule makes a small
metadata pack m+1 copies and a large one k+m columns. A root of 1 to 2 KB, whole in every domain, names these packs and the file table, and is the commit
point. A generation is published only from an undamaged store with every pack covered and every domain present. The newest one pins the sets of
its packs, so repacking cannot take away what a restore needs.

**Covered:** FORMAT.json, journal with sealed history, part pages and keys, snapshots, volume and tree roots, flush logs, manifests, authority bodies,
representations, tier policy, PROTECT.json, loose chunks, open segments. **Left out and reported:** derived indexes, caches, locks, quarantine.
**No generation, with the reason in the report:** stores with a remote (managed backup covers them), unknown entries, protection without domains.

## Results

Held out, rules fixed first (`code/HOLDOUT.md`); one online pass per release, six domains, m = 2, medians of 3 rounds (curl 2); all rows in `raw/tables.txt`.
MB written and allocated count all domains. Curl and nginx ran on the first engine, libuv and openssh on the final design.

| history | metadata / packs MB | written: coded, coded whole each time, copies | allocated: coded, copies | restore, incl. deep verify | `cp` of the whole store + deep verify |
|---|---|---|---|---|---|
| libuv, 40 releases | 12.7 / 2.9 | **58.9**, 294, 117 | **6.4**, 12.6 | 0.32 s | 0.09 s |
| openssh, 25 | 29.4 / 3.5 | **61.1**, 201, 122 | **13.4**, 26.7 | 0.53 s | 0.17 s |
| nginx, 40 | 10.7 / 2.1 | **45.3**, 211, 90 | **3.6**, 7.1 | 0.28 s | 0.11 s |
| curl, 30 | 16.7 / 28.2 | **174**, 316, 347 | **11.4**, 22.8 | 1.5 s | 0.98 s |

- **Exact:** every run's last generation came back from four of six domains with a clean deep verify; for the coded arm every root was also
  compared with the source (up to 34,678). Tests compare every covered file byte for byte for all ten pairs of five domains.
- **Coded or copied.** Simple copies give the same guarantee with the same code and time, at twice the space and writes. Coding wins only because
  DF141's encoder is there and falls back to copies when small; it would not justify an encoder of its own.
- **Most "metadata" is the open segment** (56 to 98% on the authentic histories): new objects not yet in a pack. It is written to the domains once
  here and once more in its pack's set. The journal is 0.5 to 7.3 MB; other roots are KBs. Large objects: 0.26 MB beside 403 MB of packs.

**Missed expectations.** Generations were to add at most 10% CPU: curl +4%, but openssh +13%, libuv +26%, nginx +38% (curl and nginx: first engine), with a
pass after every release: 50 to 75 ms a pass on the final design; the default interval is an hour. PUT p99 was to stay in the A/A spread: 5.2 against 4.5 and 4.6 ms with about one pass a second
(first engine 6.6 against 5.3 and 5.5); p50 +0.03 ms. Incremental writes on curl were 0.55 of whole ones, not 0.5. The first set's misses led to
DEFLATE 1 instead of 6 and lazier merging, chosen on redis: a third less written, half the time, 14% more space.

**Defects the tests found while this was built:** volume roots read after the segment cut named records past it (a dangling root in the
generation), and a retired flush log's file, reused while held open, passed for the old one. Both are now fixed interleavings (TestDF156CutOrder).
Nine planted defects are each caught (`raw/defects.txt`).

## Limits

- Domains are directories of one disk here: mechanism and bytes, not availability. Crash cases are panics at hooks, not power loss.
- What was acknowledged after the newest generation is lost with the store; the pass interval bounds it. More than 256 MiB of new packs per pass,
  or an absent domain, delays the next generation; the previous one stays whole.
- Reuse goes by names and lengths of set files; `protect check` reads them. `protect repair` writes a damaged generation anew and does not patch it.
- The domains hold the journal's key and all data, unencrypted. The rebuilt store has the lost one's identity: do not run both.
- "Atlas" D1/D2/D3/P8, named in the assignment, is in no branch (as DF146 found for P1 to R8); F47, F48 and DF119 to DF155 were read instead.

## For DF157, DF158, DF159

- **Read a generation:** `protRestorePlaces` or `openProtPlaces`, `protMetaPlaces`, `scanProtGens` (newest intact root), `protGenTable` (entries: file, dir,
  pack), `protSetReadAny`. `protMetaClass` decides what is covered: a new kind of store file must be added there, or generations stop with its name.
- **Retire a pack set** only through `protectSync`: the newest generation pins it. Older roots go before the sets only they name.
- **Persistent:** `<set>/meta/gen-<seq>.zpg`, `<set>/meta/*.zps`, table magic `ZPT1`, `PROTECT.json` version 2 (`protect init` with domains writes it; the pin's
  build refuses to sync it, reads the store as before: `raw/compat.txt`). No FORMAT.json feature. Version 1 configurations behave as before.
- **Order rule:** a root kind that names segment records is read before `protectCut`, everything it names after.
- **On merge:** run `srcmap.py` (row added) and regenerate `rgProducerSource`; 12 new tests and a fuzz target need costs (`raw/tests.txt`), as the pin is at 9.7% of 10%.
