# MA138 qualification receipts

- Regular, all three writer policies: 12 focused top-level tests per policy, including direct-ingest and pipelined-repack crash matrices, pack-v1 reference bytes, ordinary I/O failures, concurrent duplicate puts, early fsync across partial flushes, unchanged physical IDs, and independent writer progress. See raw/qual-*.log.
- Physical equivalence: cmp across all three policies for all five pack-v1 records in raw/ident-credit.tsv and four assay packs from 640 independently verified records in raw/corpus-credit.tsv.
- More concurrency: three repeats each of the pipe test, pack reopen/identity check and concurrent duplicate PUTs at GOMAXPROCS=4 for legacy, shared16, and lease16. See raw/quad-summary.txt.
- Race coverage and vet/build receipt below. No full test-suite or power-loss qualification was run.
- Race detector: independently ran five repeats of four top-level tests per credit and lease lane (20 per lane): the stalled/broken real pipe with late writer, repeated partial flushes through early sync, closed-file sticky error, and concurrent duplicate direct ingestion. All passed; raw/race-*.log.
- Standalone stdlib `go build -trimpath zeros3.go` and ordinary package `go vet .` succeeded with Go 1.27. No new dependencies.
