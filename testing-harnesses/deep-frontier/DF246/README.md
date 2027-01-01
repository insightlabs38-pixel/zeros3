# DF246: record collections in transactions with objects, trees and volumes

Contributor slot 3 of DF244-DF247; DF247 integrates and runs the gates. Pin research/next fb8fe564 (DF240-DF243), engine blob 6f5741f0.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: DF204, 188, 236, 239, 243 and the source; SQLite's atomic commit (its
super-journal is the intent's relative: one name decides for many files) and FoundationDB's developer guide (read conflict ranges, which the
conditions below resemble; results nobody knows). The LMDB paper and perf-book were not consulted.

## Gap and choice
A record batch (DF236) had its own commit point, a rename. Two collections, or a collection and the files it names, passed through states
that belong to no revision: an observer saw them in 459 and 476 of some 3430 looks (below). Compared: a coordinator of its own (a second decision and
recovery), a journal row for every record generation (each batch pays for the namespace's queue), collections as participants of DF204's
transactions. Taken: the last. One journal frame decides, as for trees and volumes.

## What was built (zeros3.go 16zx, 16zz4; transaction API version 3)
- **Participant** `{"records": ID, "create" | "expect", "commitment", "from", "batch", "note"}`: a conditional batch, another generation by commitment, or
  a batch over that; always one generation, so its number is known before. `expect` may be left out with a batch alone.
- **Conditions** on collections that do not change: the head; only some keys (`check`); or `since` N with `ranges`: nothing in these
  key ranges changed after generation N, phantoms included. Looked at before anything is stored, and again in the queue if the head moved.
- **Writer**: the collection's lock, now with a context, held from staging to the end; `vols.mu` only guards names. Order: collection locks and other
  writers (by kind and ID), queue, `vols.mu`. Readers never wait for it.
- **Staging** factored out of `RecordsCommit` (`recPlan`, `apply`, `succeed`, `as`, `recSeeker`), which keeps its meaning. It read all rows between a batch's
  least and greatest key; it seeks now.
- **Seams in Go**: `next` (whole content by code) and `lastBatch`, called once the other roots are staged, with their numbers, commitments and contents.
- **Through it**: `records revert`, collections in stages (16zx3: fork, check down to the values, commit, discard), `transaction -store DIR`,
  owners (claims, refusals). Fixed: the owner's row of a removed collection stayed.
- Fence: store feature `recordstxn`, row kind 3; `journal unseal` takes it away. Roots and nodes keep their bytes.

Meaning: conditions and batches see the state that the new generation follows. What a client read earlier is a snapshot read: without its keys or
ranges as conditions two clients can each miss the other's write. One store, one writer process; nothing distributed.

## Results (raw/lab.jsonl; medians; same host, processes interleaved)
Ten published revisions of OWID's CO2 data (about 50,000 rows, an index by emissions per head, three files of 14 MB, a pointer; every row of every
revision read back and equal), 3 rounds:
| | pin, four steps | pin again | four steps, this build | one transaction |
|---|---|---|---|---|
| wall, ms (sum of 10) | 2996 | 2934 | 2931 | **2495** |
| CPU, ms / written, MB | 3788 / 622 | 3712 / 622 | 3694 / 622 | 3689 / 622 |
| looks at a mixed state (2 runs) | 459 of 3420, 476 of 3434 | | | **0 of 2996, 0 of 3003** |

The two are not the same promise: a crash between the steps leaves some of them; the transaction leaves all or nothing.
| a batch on 300,000 records, ms | pin / again | this build |
|---|---|---|
| 2 keys far apart | 83 / 82 | **0.73** |
| 20 scattered | 84 / 84 | **2.1** |
| 1000 scattered | 112 / 114 | **36** |
| 1000 neighbours | 1.76 / 1.80 | 1.82 |
| 50,000 neighbours | 57 / 58 | 59 |

| collections, 5 puts each, ms | 1 | 2 | 8 | 32 |
|---|---|---|---|---|
| batches one after the other | 0.56 | 1.3 | 5.2 | 20 |
| one transaction | **1.2** | **1.9** | 3.4 | 10 |
| intent durable to names in place | 0.11 | 0.15 | 0.23 | 0.53 |

- Another client's 4 KB PUTs, p50/p99: alone 0.14/0.39, beside batches 0.19/0.57, beside transactions 0.21/0.79 ms.
- Four clients on a collection that somebody else keeps writing, 3 s: by its head **0** transactions of 1235 and 1068 tries; by key 505 and 492, by range
  452 and 437, without a retry. Use the head only for what depends on all of it.
- A range condition over 30 generations 13 us, a whole diff 2 ms. Opening with a decided transaction whose 32 roots lack names: 12.7 ms, else 1.7 ms.

## Proof
- A model written from the documentation (collections, tree, volume, objects): 6 runs of 80 random steps, every generation compared record by record.
- SIGKILL at 14 places in two publication modes, then a read-only open, two opens, and work going on; intents that come back, torn and missing roots,
  a foreign root in the place, poisoned journal; lost answers and receipts from the journal; a counter with conditions loses no addition.
- Workflow: rows, index, files, disk and pointer per run; captures beside it are each of one run; an archive (DF243) carries all runs to
  another store with equal commitments, where transactions go on.
- raw/defects.txt (planted), raw/tests.txt (lanes, race, fuzz, seconds of the new tests).

## Negatives and limits
- One small collection alone is twice as slow in a transaction as by a batch (three more syncs, as DF204 found). Batches keep their own path.
- A transaction holds its collections' locks while it stores; other writers of the same collection wait, without a time limit but their context.
- Merge by key was left out: DF247 had written one on the pin. Captures' revert, fork and apply of collections are DF247's wiring.
- Views (16zx2) do not take collections; the root transfer between servers does not either.
- No power loss, one host. Settled size was not compared: the three maintenance passes took 90 s a process (pin 128.1 MB, same steps here 128.2 MB, one run each).
