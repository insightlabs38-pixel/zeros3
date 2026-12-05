# Reproduce LR47

Pin closed DF40 `71441eebdf2d614abc7c912fd19a150460d65c1b`, Go 1.27.0,
and verify `raw/source.sha256`. Use Python 3 standard library for source
acquisition. Sources are public; no checkpoint byte slices are committed.

1. Acquire with `python3 code/acquire.py sources.json corpus`, then run
   the same command with `--validation-only` and `--large-only`. The
   script insists on matching HTTP 206 ranges, source size, dtype and
   geometry and caps bytes consumed per checkpoint. Compare each JSON
   manifest with `corpus/`. Set `LR47_CORPUS` to the output directory
   and `LR47_CONFIG` to the absolute path of `sources.json`.
2. Generate an experiment copy with
   `python3 code/expose.py PATH_TO_STOCK_ZEROS3.go zeros3.go`, then gofmt
   and copy all `lr47*test.go` files into that scratch directory. The
   two hooks only inject a deterministic plan during a test. They do
   not change any encoded format, proof, or decoder.
3. Run `go test -run '^TestLR47ExactPortfolio$' -v zeros3.go lr47*test.go`
   with `LR47_PART=fit`, `holdout`, `validation` or `large`.
   `LR47_COEF2=1` includes two-byte coefficient tests. The original
   holdout receipts have only four-byte factors. Capture separate logs.
4. Run `TestLR47BlindSampleScreen` on the same fit and third validation
   regions and the independent large lane. The prospective estimator
   demands a 1%/256-byte margin before viewing the complete actual cost.
   The largest-sample-drop calculation is an exploratory negative-control
   adjustment and was rechecked on the untouched larger lane.
5. `TestLR47PhysicalReaders` ingests local real slices, publishes packs,
   applies DF40's native authority and checks its authenticated reads.
   Trace metrics are pack read requests and verified CAS payloads, not
   kernel physical misses. `TestLR47AppliedArchiveTrial`, when present,
   also applies separate stock and factor-enabled migrations in scratch
   stores, reclaims original redundant chunks and verifies the retained
   records and signed whole/range HTTP receipts after reopen.
6. `python3 code/aggregate.py raw` yields the comparison and admission
   panels. Selective race/build logs are preserved separately.
