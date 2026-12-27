# DF232: protection classes per root, placed apart, and parity rows for open segments

Contributor slot 1 of DF232-DF235; DF235 integrates and runs the gates. Pin research/next 7db1c913 (DF228-DF231). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; one disk. **Nothing here is independent hardware or a durability probability.** Read: 16j-16j4,
16k, 16zo usage owners, 13d carry, DF141/156/159/180/201/229 reports; Ceph EC and LRC (failure domains, locality), LESS and DRBoost (FAST26:
substripes and repair reads); none of their kernels is ported. Receipts: raw/notes.txt.

## What was missing (cost map on the pin)
- **One m for every pack.** PROTECT.json has one k/m; a root that needs more makes the whole store pay it, and scratch data pays the same.
- **A root's closure is spread.** grpc's newest release in bucket gold reaches all 9 packs of the store (9.4 of 45.6 MB): a per-root class
  over shared packs costs exactly the store-wide m (raw/classes_lab.jsonl: 15.4 MB of sets both ways, base m=1 5.3 MB).
- **DF201's copy beside the store** is mostly the open segment (3.3 MB: every small object of a store under 32 MiB) and the journal.

## Compared
Taken: per-root classes (shared closure), placement by class, parity rows. Not taken: LRC/LESS-style local groups in domains (another
kernel; repair reads only matter on real devices we do not have); erasure columns across pool members (DF229: a column restores no root
alone); a store-wide higher m (the incumbent the classes are measured against).

## What was built (section 16j5, and in 16j, 16j3, 13d)
1. **Classes** (`protect class -root bucket:NAME|volume:ID|tree:ID -m N [-whole] | -remove`, POST `/_zeros3/v1/protect`). A root is a usage
   owner (bucket with versions, uploads, snapshots; volume or tree, all generations). A pack's need is the strongest class among the owners
   of its live records (the usage scan, copy reads use); others ask the base m. m=0 beside the store: no set; `whole`: k <= m, parity
   alone rebuilds the pack. Domains: k+m domains, the metadata generation takes the strongest class. PROTECT.json version 4 (base_version).
2. **Durable reshaping.** New shape encoded before the old set goes (16j's path); a scan that is not complete lowers nothing.
3. **Receipt** (`protect commitments [-deep]`, GET `/_zeros3/v1/protect`): per root packs, packs at class (spread checked in domains), shared
   packs, loose records and how many of them the newest generation holds, metadata protection, with -deep every slice and pack proven; sealed.
4. **Placement.** The protect pass records packs whose records ask different things and would cost less apart (protSplitGain, less 1/16 of
   rewrite); maintenance rewrites them when nothing else is selected (like maintJoin), records keyed by class; later carries and small
   merges keep classes apart. Packs whose records are coded together (reference, dictionaries, related records) are never split.
5. **Parity rows** (supplementary, DF201 overhead). Beside the store, a generation (version 2) keeps each open segment's whole rows of 16
   pieces as 2 (=m) parity pieces and copies only the last row; `protect init` writes `segment_rows: parity`, `-segment-copies` keeps
   DF201's copy. Mending rebuilds a piece from its row in the live file.

## Results
| sets, MB (overhead) | base m=1 | store-wide m=3 | m=1 + class gold m=3 |
|---|---|---|---|
| grpc releases, recompressed (classes_plain) | 1.26 (.31) | 2.39 (.59) | 2.39 (.59): coded together, not split |
| gzipped files interleaved, gold shares (classes_shared) | 1.77 (.13) | 5.16 (.38) | **4.67 (.37)**, 1 pack split, 3.6 MB rewritten |
| gzipped, gold = client-go, disjoint (classes_disjoint) | 2.36 (.13) | 6.90 (.38) | **3.47 (.23)**, 3 packs split, 10.5 MB rewritten |
Every class receipt met and -deep verified. Classes scan 25-48 ms per pass on these stores. Placement costs one rewrite of the split packs.

DF201's own lab (raw/life_grpc.jsonl, 2 rounds interleaved): generation **3.0 -> 1.78 MB**, 26% -> 16% of store and sets (target 8%
not met), metadata written 4.56 -> 3.92 MB, server CPU within the pin's spread. 120 of 120 bad-block trials exact (trials_grpc.txt).

## Limits
- A class promises shapes of sets, not devices. Content outside packs is protected as the generation is. Remote packs: outside.
- Placement helps only where a class's records are a minority of their packs and stand alone; on compressed families it stays off.
- Parity rows: the loss of a whole open segment, or 3 pieces of one row, is no longer mended (a copy did); `-segment-copies` keeps that.
  What is left of DF201's overhead: the journal's copy and one pass of superseded pieces. Older builds refuse PROTECT.json 4 and keep their
  own generation (version 1) where a version 2 one is (raw/compat.txt).

## Proof
7 tests and a fuzz target (raw/tests_df232.txt, 2.1 s): independent oracles of packs per root and of every root's bytes; eligible and
ineligible losses side by side; lowering with a crash between encode and retire; incomplete scan; domains with 3 of 5 lost; placement settles;
parity rows mended at start, in a row, in the copied row, cut, at open, 25 random blocks, growth; HTTP. 89 focused tests (raw/regress_normal.txt,
84 s), DF232 under retire-all, race on the stateful ones, fuzz 60 s. DF201's fixtures init with SegmentCopies to keep their contract.

## For DF233-DF235
- **Taken:** 16j5 (protClass, protNeed, geomFor, protClassify, protClasses, ProtectReceipt, protectSetClass, writeProtConfig, CLASSES.json,
  maintClassSplit, maintClassKey, maintClassSmall, protSplitGain, packEncoding.class); protectConfig.Base/Classes/SegmentRows;
  generation version 2 Parity, protPackLive rows, mendSource.live, protRowPieces; MaintReport.class_split_packs; `zeros3ProtectPath`.
- **Seams:** DF233 degraded reads may take pack shapes from protect/CLASSES.json (a record, not a decision). DF235: ProtectReceipt per root.
- **Not regenerated:** source map (a 16j5 row; toc_check fails on shifted lines until then), producer sums, test costs (raw/tests_df232.txt).
  **No gate was run**, by assignment.
