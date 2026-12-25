# DF188: many objects changed at once, all or none, by one durable record

Contributor slot 1 to DF191, which integrates and runs the gates. Pin research/next bf6bbafe (DF184-DF187, engine 3ffafc0f). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. DF40, 56, 75, 104, 144-147, 163, 182, 184, 186 and the current source were used; "Atlas" is in no branch.

## What was missing (cost map on the pin)
- Journal bytes (DF144), long manifests (DF145), receipts (DF146), shared barriers (DF147) and scope roots (DF182) are done. The namespace checkpoint rewrites its table about once per
  table size of new journal (`nsDebtDue`), so sharing pages would help only stores of many millions of rows whose changes lie close together: not taken.
- **No two keys could change together.** Members of a commit group share an fsync and nothing else. Renaming a prefix was N copies and N deletes, 316 journal bytes and one new manifest per
  object, with every state between visible, and no way to repeat it safely. A result directory and the pointer that names it could not appear at one instant.

## What was built (zeros3.go, section 16zq; docs: protocol "Transactions", OPERATIONS "Changing many objects at once")
1. **`POST /_zeros3/v1/transaction`**, Go `Store.Transact`, `zeros3 transaction`, `zeros3 rename`: put, copy, move, delete, by key and prefix, under conditions (ETag, version, existence, empty prefix).
   Sources are read in the state before, each key is written once, so names can be traded and a prefix can replace another (`replace`). An operation ID covers the whole.
2. **A moved object keeps its manifest.** A move is a row of the namespace, 182 journal bytes, whatever the object's size; nothing is read. What was there stays a retained version.
3. **Record type 14 in parts.** Each part fits a publication unit, and the change counts when the last part is read. A crash leaves inert whole parts, never a torn frame, so recovery cuts nothing.
   Everything that reads the journal is handed the ordinary records that the rows stand for; folds, receipts, marks, snapshots' logs and caches needed no second format.
4. **Several units behind one barrier.** Commit groups larger than one unit (DF184's case, 1000 long keys) use them too: one fsync instead of two, and no torn tail.
5. **Two defects found and fixed.** `journal unseal` failed on every folded store that never wrote units. A seal guessed its cuts from the number of frames, and so did not fold after a transaction.

## Results (held out: code/HOLDOUT.md; three rounds, medians, every key compared; raw/holdout.txt). Candidate / pin, the pin against itself in brackets
| | wall | server CPU | written | requests |
|---|---|---|---|---|
| rename 6806 objects of Django 5.1.3 | **45 / 514 ms** [0.94] | 60 / 790 ms | 2.3 / 7.8 MB | 1 / 6813 |
| rename 4882 objects of Node.js 22.11 | **27 / 383 ms** [0.98] | 40 / 620 ms | 1.6 / 6.0 MB | 1 / 4887 |
| next Django in place of the served one, with a pointer | **50 / 637 ms** [0.96] | 70 / 920 ms | 3.2 / 9.1 MB | 1 / 6817 |
| next Node.js likewise | **40 / 398 ms** [1.01] | 50 / 640 ms | 2.2 / 7.0 MB | 1 / 4888 |
| 2000 pairs of small puts (Django, Node.js) | 0.55, 0.59 [0.91, 1.00] | 0.57, 0.60 | 0.84 | half |
| 4000 PUTs, 16 connections (same) | 0.91, 0.80 [0.87, 0.96] | 1.02, 0.86 | 1.00, 0.70 | same |
| 4000 deletes | 1.06, 1.04 [0.95, 1.20] | same | 0.99 | same |

- While the pin renamed, all 20 looks of a poller found the prefix half moved; with a transaction none of 22 did. For the replacement the poller could not tell the pin's states apart
  (0 of 30: two patch releases differ in few files), so that row proves nothing about visibility.
- 0.80 and 0.70 in the PUT control of Node.js is no gain of PUTs: the pin wrote more before, and background work fell into its run. Django's store does not show it.
- **Scale** (synthetic, in process, raw/scale.txt), 100,000 objects moved: 0.74-0.82 s against 5.2-5.4 s, CPU 1.1 against 7.9 s. After prune, seal, fold and gc: history the same (16.2 MB),
  the store 76 instead of 108 MB, since no manifests were written.

**Expectations.** Met: rename, pairs, no mixed states, controls within the spread or better. **Missed:** Django's replacement wrote 0.351 of the pin's bytes (bound 0.35). Node.js's replacement
took 0.100 of the time, on the bound; one more round on the final engine (raw/holdout_final_engine.jsonl) gave 0.125 there and 0.098 for Django.

## Costs and limits
- **Other writes wait for a whole transaction**: the longest took 0.74-0.82 s beside 100,000 moves (0.02-0.06 s beside copies). Reads wait only while it is applied, 0.09-0.10 s against 0.01-0.02. At 10,000 objects 80 and 8 ms.
- 1,000,000 changed keys (a move changes two), 8 MiB of content in the request; larger objects are put first and moved. A journal frame is written twice (unit and log), as for any PUT.
- One request, no sessions or isolation between requests; volumes, trees, buckets and multipart uploads take no part. A moved object keeps `Last-Modified`, which CopyObject does not.
- The first transaction fences the store (`objecttxn`); older builds refuse it until `journal unseal` (raw/compat.txt). Replay holds a transaction's parts in memory until the last.
- Crash cases are SIGKILL at ten points, cut journals and failed writes; no power loss. One VM.

## Proof
Model of contents and retained versions, written from the documentation, over 2800 random steps with seals, folds, prunes, checkpoints and reopens; a replay of the original frames, sequences included; kills, cuts at every
part, lost journal tails, ENOSPC between two commits; readers and shared opens beside a writer; marks, live graph, snapshots' logs, cursors. 18 planted defects are caught (raw/defects.txt). raw/tests.txt has the runs.

## For DF191
- Taken: section 16zq, record type 14, magic `ZJT1`, feature `objecttxn`, `/_zeros3/v1/transaction`, discovery field `transaction`, commands `transaction` and `rename`. A row for srcmap.py is there; source map lines and
  `rgProducerSource` are not regenerated (TestDF45ProducerIdentity fails until then).
- **A new reader of journal frames must pass them through `transactionParts.feed`** (or `.each`), which hands on ordinary records. A new kind of row in runs: rows may share a sequence now.
- Changed outside 16zq: `commitTxn` (several units), `txnUnitFits` (now of `Journal`), `scanRunBlock`, `foldStat.add` (takes the payload), `foldScan`, `foldCuts`, `writeSealSegment`, `unfold`, `unsealJournalStore`, `readSuperseded`, `applyRecord`.
- `budgetTx.planTransaction` judges a transaction per scope as a whole. Not touched: locator, packs, placement, recovery between domains.
- Costs of the 11 new tests: raw/tests.txt, about 7 s in all; they are not in the registry.
