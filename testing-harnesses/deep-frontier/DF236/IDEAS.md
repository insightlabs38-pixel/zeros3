# DF236 ideas (beyond this mission)

- **Content-committed overlay runs.** Keep `contents` a function of the records while sparse batches write only a run: commit to the
  folded map by a digest computed incrementally (e.g. a multiset hash of rows beside the node digest), write runs as file trees do, and
  fold at the next dense batch or by size. Would bring sparse generations from ~173 KB to ~9 KB on the orders workload (raw/lab.txt,
  tree arm), but changes what `contents` means and what a diff can skip; needs its own format version and qualification.
- **SQLite and LMDB adapters.** A consumer that already keeps an embedded database could map its pages to a volume (DF140) only from a
  consistent snapshot (SQLite backup API, LMDB copy); a record collection is the native form. A small exporter from the backup API's
  output to a records batch would be an external tool, not engine code.
- **Range-partitioned collections across pool members** (DF228-DF231): the content-defined cuts make split points stable, so a
  collection could be sharded by key range with each shard's generations committed together through 16zx.
