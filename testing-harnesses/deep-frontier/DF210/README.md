# DF210: the difference of two contents as a portable file, applied to any kind of root

Contributor slot 3 to DF211, which integrates and runs the gates. Pin research/next 55807f47 (DF204-DF207, engine 367e0d4c). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, Go 1.27.5, loopback. DF150, 158, 162, 163, 172, 187, 191, 199, 204-207 and the current source were used; RFC 3284 as xdelta3 3.1.0 and open-vcdiff implement it. perf-book was not consulted.
The Btrfs, OCI and UnixFS pages were not opened: ranges of any root by reference are already there (DF163, DF199).

## What was missing (cost map on the pin)
- Within one server, ranges go from any kind of root into any other. **Between servers only whole generations travel**, to a root of the same kind that holds the generation they build on. An image that is a volume here and an object
  there, or an ordinary file, had to be sent whole; nothing could be read by another program except as a whole file or tar.
- Not taken: a format of our own (nobody else reads it); OCI or UnixFS exports (a DAG of whole blocks, no edits); applying a recipe of `compose` elsewhere (it names IDs of the first server).

## What was built (zeros3.go 16zz; OPERATIONS "Patches", PROTOCOL "Patches")
1. **`zeros3 patch create|apply|show`.** Either side is an object version, snapshot entry, volume generation, tree file, or a local file. The file is VCDIFF as xdelta3 writes it, with sizes, SHA-256 and typed metadata as JSON in its application
   header; `-plain` is the RFC alone. Its only outside reference is the base, by size and, for objects, SHA-256; without a base it is self-contained.
2. **Made from rows:** chunks and holes that both sides have are COPYs and are not read, in whatever form the store has them. The rest is matched against what the target took from no place of the base.
3. **Applied as a composition** (compose 4): long COPYs name chunks of the base. If the base is the head of what is written, only what changes is written. Conditions, receipts, owners and budgets are those of compose. A result without the
   right SHA-256 is not published.
4. xdelta3's own patches apply, its `lzma` included, through the store's LZMA coder. No store format, feature or journal record is new.

## Held out (code/HOLDOUT.md; raw/heldout-second.jsonl; medians of 3; the final engine, a set fetched after the last change of the planner)
| | Scrapy tar, object to file | lxml .so, object to file | 512 MiB ext4 image, volume to object | SQLite, file to volume |
|---|---|---|---|---|
| travels, MB: whole / xdelta3 / **patch** | 1.11 / 0.058 / **0.058** | 5.30 / 1.31 / **1.14** | 537 / 0.55 / **0.48** | 13.5 / 0.64 / **0.56** |
| make and apply, s: whole / xdelta3 / patch | **0.04** / 0.38 / 0.12 | **0.05** / 1.14 / 2.35 | **1.09** / 3.84 / 1.75 | **0.15** / 0.90 / 0.65 |
| over both sockets, MB: whole / xdelta3 / patch | 2.2 / 4.3 / 0.13 | 10.1 / 20.7 / 2.3 | 553 / 1107 / 0.97 | 27 / 53 / 1.1 |
| store grows, MB: whole / patch | 1.11 / 1.11 | 4.76 / 4.37 | 16.4 / 16.4 | 13.0 / 12.7 |

**On loopback copying the whole is fastest**; a patch pays where bytes do. All 36 results are exact, and both foreign programs read every patch.
**Expectations.** Met: E1, E2 (0.87 to 1.00 times xdelta3's size), E5. **Missed: E3** (half of xdelta3's time): the .so takes twice as long, most of it LZMA of 2.6 MB on one core (with `-raw` 0.16 s, not 1.9, to make); SQLite 0.72; the image 0.46, not a quarter. **Missed: E4**: 29.8 MB
were read of an image that holds 15.7 MB on either side, because most files changed.
**The first set** (networkx, scikit-learn, Django) is development data: its first round showed a sparse patch 3.2 times xdelta3's size, holes having broken the COPYs, and content that moved was not found. After both changes (raw/heldout-first-final.jsonl):
image 8.1 kB (was 23.8, xdelta3 7.4), of 43 MB a side 9.9 MB read; SQLite 12.3 kB against 9.5, a miss of E2; the .so 344 bytes against 129, the header.
An incremental archive of the first pairs, which keeps IDs and needs the same snapshot there, was as large as a full one: 1.19 MB for a patch of 0.16.

## Proof
- A decoder written from the RFC in the test, xdelta3 and open-vcdiff agree with the engine; fixtures that xdelta3 wrote are in testdata/df210. Every byte of three patches changed and every length cut: refused or right.
- Patches of 13 contents of all kinds, applied on a second server after the first store was deleted, to objects, files and volumes; objects equal those of a PUT, chunk list included. With all bases deleted and collected they stay.
- 25 kills of a server while patches went in place (code/kill.py); race detector, both storage modes, fuzz (raw/tests.txt). 29 of 30 planted defects are caught, nine only after tests were added. **One is missed** (raw/defects.txt): it costs the reuse of a chunk at a
  window's border, no byte.
- The tests found three mistakes of mine: an unread byte after long runs, a spool that failed in, and then removed, the store's `tmp`, and owners who were not told of the feature.

## Limits
- One content per patch. For volumes and tree files the new content is read once to make it and once to apply it, holes included (about 1 s for each GB). Bases that are volumes or files have no SHA-256 in the patch: a wrong one is noticed at the end.
- At most 1 GiB is applied, in the client's memory; the server spools above 8 MiB. If more than 16 MiB of the base are left over, content that moved is only looked for near its place.
- Not read: VCD_TARGET, own code tables, djw, fgk. One host, SIGKILL, no power loss.

## For DF211
- **Taken:** section 16zz, route `GET /_zeros3/v1/patch`, headers `X-Zeros3-Patch-Bytes` and `X-Zeros3-Patch`, discovery `patch` 1 and `compose` 4, command `patch`, testdata/df210.
- **Changed elsewhere:** `composeInput` has `rows`, `man`, `ino`; `composeReader.more`; `FileTreeOp.patch`; `manifestRefs`, `VolumeReader.extents` and `FileTreeFileReader.extents` take a pin; `ownerOps`, `ownDiscovery`; TestDF172ComposeVersions asks with version 5.
- The source map is regenerated (code/map.py PIN does it again on the merged tree); **producer source and sums are not** (TestDF45ProducerIdentity fails until then). Costs of the 12 new tests: raw/tests.txt.
