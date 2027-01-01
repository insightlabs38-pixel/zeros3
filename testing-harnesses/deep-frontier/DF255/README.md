# DF255: a vector question goes where it is cheapest: in memory, on disk, in a remote pack (section 16zz17); integration of DF252-DF255

Integrator and publisher of DF252 (cells, 16zz14), DF253 (compact indexes, 16zz15), DF254 (builds in parts, 16zz16); details in their reports. Pin research/next 7498f738 (DF248-DF251).
Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: VA-file (Weber 1998), ski rental, DiskANN, SPANN, 16zz10-16zz13, 13g, 16zj. Nothing ported.

## Gap and choice
Old generations may lie in remote packs, and on the pin nothing that answers vector questions knows it: a walk at an old generation is 42 requests one after the other (1.36 s at 30 ms), the exact way 142 (1.30 s).
In memory it is the other way round: mode auto took the walk in 7 ms where all rows take 1.6. Map nodes are always local, so what a way will fetch is known before a byte is read. Compared: a threshold by rows
(wrong on one side or the other); prefetching the whole index (300 times the bytes); **a price for every way from where its content is, and one account that plans, charges and bounds every read**.

## What was built
- **Ways**: rows, codes, a walk, cells; each priced by what is not in memory, what is remote, requests as they will be merged, and the link as it was measured. `-explain` shows all. Auto prefers a complete
  answer unless an approximate one is 1.5 times cheaper. What a session paid for a few rows at a time counts towards fetching all (ski rental); `-expect-questions` says it beforehand.
- **Complete answers by codes**: the bytes an index keeps for every row give a lower and an upper bound of every distance; only rows that can be among the k are read. True for graphs, cells and compact indexes, all metrics.
- **Budget**: `-remote-bytes`, `-remote-requests`. Ways over it are not taken, and a way under way stops with an error, never with less of an answer. The answer carries the account.
- **Vector snapshots**: `vectors keep` names a generation together with the index generations that answer for exactly its contents (commitments are checked); kept, archived, imported and asked as one
  (`query -snapshot`), never answered by a newer index. `vectors places` says what is in memory, local or remote.
- **Integration**: one account of reads in all three new index kinds, one way to open any of them, `-kind graph|cells|quant`. Graphs stay the default. An expression over local content goes to a graph first.

## Results (raw/; k 10, 30 ms, 60 MB/s a stream, loopback; "cold": empty caches, the old remote generation)
| GloVe, 900,000 x 100 | rows | **complete by codes** | walk | cells, approx | compact, approx | complete: cells / compact |
|---|---|---|---|---|---|---|
| cold, one question | 7.8 s, 346 MB | **0.40 s, 2.9 MB** | 20.8 s at .95 | 1.1 s | 0.88 s | 4.0 / 5.9 s |
| in memory | 99 ms | **26 ms** | 142 ms at .96 | 15.5 ms at .94 | 19 ms at .99 | 255 / 146 ms |

- 90,000 rows, cold: SIFT 0.15 s by codes, 0.45 s rows (pin 1.30 s); GloVe 0.26 and 0.82 s. 100 questions one after the other: rows 1.7 / 2.7 s, codes 4.7 / 5.8 s, **auto 1.9 / 3.3 s**, auto told of 100: 1.9 / 2.4 s.
- In memory, GloVe 90,000, pin and here in turn (raw/ab.txt): auto 17 and **7-8 ms**, now complete; 20 at once 83-93 and 51-53 ms; exact equal; with an expression 6.1 and 7.0 ms, spread of a run as large; effort 64 is 1.3 and 1.9 (another index, higher recall).
- Judge (the released command, numpy float64): **640 of 640 complete answers equal**; approximate recall .98-.99, SIFT's graph .90. A snapshot went through an archive into an empty store and answered there.
- **Found by it**: a cells pass larger than its cache read each page again a request at a time (25 s, now 2.5); copies of a row in several cells counted as several rows in a bound; an expression
  went to the compact index because it was best without one (10 ms for 5).
- tests.txt: group and neighbours in both modes, race. defects.txt: 46 planted, 45 caught; 11 of them only after the tests were extended.

## Negatives and limits
- Duplicate (hedged) requests and a few map nodes of opening are not in the account; with hedging off it equals what the remote counted, by test. A budget is thus exact only without hedging.
- Prices are constants of this host: mostly within 2, up to 2.4 times the time measured. Among warm indexes the choice may be twice as slow as the best one (raw/ab.txt: auto 7 ms, rows 3.6; effort 64: 1.9 ms for 1.3).
- The link is a model over loopback, no real object store was asked. Eight requests at a time bound wide questions. Times of a million's builds (712 / 174 / 57 s) had other work beside them.
- Complete by codes trusts the codes of the index: `vectors index-check` proves them, a question does not. Recall was measured with few questions here; the peers' reports have more.
- Not seen by a test: map nodes that are remote while all rows are local; the tier policy does not make that.
- Cold walks of a graph stay slow (561 waits): nothing here makes them wide. A cold question should go by codes or cells.
- Gates (raw/gate.txt): fast passes, first run. **Authority failed once**: TestDF228Partition ended before the last message of its network, a race that the pin has too. The network waits now (test code
  only); authority then passed in full. fast was not repeated for that one test file.
