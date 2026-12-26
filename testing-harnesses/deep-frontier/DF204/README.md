# DF204: file trees, volumes and objects published by one decision

Contributor slot 1 to DF207, which integrates and runs the gates. Pin research/next ae0cc03a (DF200-DF203, engine 9cb43f34). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF140, 148-150, 156, 163, 179, 184, 188, 197, 199-201, the current source, Iceberg's specification (part of it), Chardonnay's abstract. perf-book was not consulted.

## What was missing (cost map on the pin)
- Transactions (DF188) change objects only. Trees and volumes have generations, each published by its own rename; DF196-DF199 made them writable online, and any request still makes one root. A pointer and what it names, or an image and its description,
  pass through states that belong to no release: an observer saw them in **6 of 6** transitions below.
- A capture (DF179) records one instant of roots that are published already. It helps readers that look there first, and undoes nothing for the others.
- Compared and not taken: a row of the journal for every generation (every volume commit would pay for the namespace's queue); a group head as one more root (readers of plain names still see the states between).

## What was built (zeros3.go 16zx; protocol "Generations of trees and volumes in a transaction")
1. **`roots` in `POST /_zeros3/v1/transaction`** (version 2; Go `Store.Transact`, `zeros3 transaction`): the next generation of up to 32 trees and volumes with any changes of objects. Each names the generation it follows (`expect`) or is new.
   Content is `from` another generation, by reference, or operations and ranges. The new number is always `expect` + 1, so an object of the same request can name it. `if` can also fence roots that do not change.
2. **Staged outside, decided by one frame.** Roots are stored under temporary names and, with the journal's end, in an intent. The frame of the transaction, now with a row per root, is the decision. Then names and rows change while nobody can look.
3. **Recovery** at an owner open completes a decided intent or drops it. A read-only open that meets a decided, incomplete one is degraded. Folds wait for intents, and a metadata copy (DF156) is taken again if a transaction came between its halves.
4. **Reservations**: a participant has one writer from the start; a root in `if` holds still for one journal append, and others' publications of it wait instead of failing. If the disk leaves the outcome open, participants and collection stop until the next open.

## Held out (code/HOLDOUT.md, committed before the fetch; raw/holdout_score.txt; sums of 3 transitions, medians of 3 rounds; every file and image compared)
| | dataset: sympy 1.12.1 to 1.14.0 | image: jupyterlab 4.2.0 to 4.3.5, 160 MiB ext4 + metadata |
|---|---|---|
| wall, ms: pin / same steps on this build / **prepared in a fork, published at once** | 227 / 233 / **245** | 164 / 167 / **176** |
| CPU, ms | 486 / 508 / 504 | 287 / 291 / 291 |
| written, MB | 38.7 / 38.7 / 39.2 | 22.2 / 22.2 / 22.3 |
| **looks at a mixed state**, one after another / prepared | 3 of 151 / **0 of 152** | 48 of 131 / **0 of 141** |
| the transaction by itself, median (max) | 2.4 (2.9) ms | 3.8 (4.8) ms |

Settled stores: 26.6 (pin), 26.8, 26.7 MB. All six expectations were met. Preparing in a fork costs 5% of the wall time.

**Small generations** (synthetic, raw/micro.txt, p50): 1 root with a pointer 1.4 ms, against 0.8 one after the other; 8 roots 4.4 against 6.4; 32 roots 13.7 against 25.6. Written: 0.97-1.18 of the separate bytes. In the namespace's queue a
transaction takes 0.16 (1 root) to 0.44 ms (32). The first form listed each participant's directory there: 8 ms at 32 roots, and p99 of another client's PUTs of 5-7 ms.
Now that p99 is **0.67-0.88 ms**, against 0.43-0.51 beside separate publications and 0.35-0.45 alone.

## Proof
- A state machine written from the documentation: 6 runs of 90 random steps (transactions, single publications, deletions, collections, seals, folds, reopens), every generation compared byte for byte.
- SIGKILL at 15 points in both ways of publication; intents that come back after a crash, torn and missing roots, a lost journal tail, folds and copies in the critical moment.
- Readers one after the other, captures, read-only opens, other writers and maintenance beside transactions, also under the race detector.
- 33 of 33 planted defects are caught (raw/defects.txt), six of them only after the tests were made stronger. Runs: raw/tests.txt.

## Limits
- Two requests are two looks: one consistent look at several roots is a capture, or the pointer and then the generations it names (DF205 has read views).
- A volume open in a session or a tree mounted for writing cannot take part (409): publish it from a fork, or close it. Buckets with S3 versions refuse, as in DF188. Not for stores with grouped journal frames (opt-in J2).
- If a scan of all roots holds their lock at that moment, the queue waits for it. That was not measured with very many roots.
- An acknowledged transaction costs three more syncs than its parts need: the intent, its name and its removal. For one small root alone it is slower than two requests.
- The store is marked `roottxn`; `journal unseal` takes the mark away. One host, one virtual disk, SIGKILL and copies; no power loss.

## For DF207
- **Taken:** section 16zx, store feature `roottxn`, `transaction` 2 in discovery, transaction row kind 16, `journal/roots-<uuid>.zrp` (`ZRP1`). srcmap.py has its row.
- **Interfaces:** `Store.stageRoots` (all that comes before the queue), `rootPart.stage` (takes a root that is complete but for its name), `rootTxn.reserve/install/end`, `volState.await`, `transactionParts.root` (is told of the rows).
  **New code that publishes or removes root files must go through `publishStaged` and `removeRoots`**, and new code that lists or reads them through `rootGenerations`, `rootIDs` and `readRootFile`.
  A new reader of journal rows sees no roots unless it sets `transactionParts.root`. For DF205: `vols.txns.installs` counts transactions that took effect; under `vols.mu`, then `mu`, both sides hold still. For DF206: `from` takes any generation that staging has verified.
- Also moved out of their callers: `treeMissing`, `composeRanges`, `ownSources`, `makeRootDir`. One expectation of DF188's tests changed (version 2 is no longer refused).
- **Seen on the pin too, not changed:** with trees, volumes and captures written beside explicit maintenance passes, the live graph's audit reports "extra chunks" or "extra manifests" and drops the graph (9 to 14 times in 1.5 s on the pin;
  fewer with transactions). It keeps too much, never too little, and is rebuilt; the cause was not looked for.
- Not regenerated: source map lines, `rgProducerSource`/`rgProducerSums`. Seconds of the 11 new tests: raw/tests.txt. **No gate was run**, by assignment.
