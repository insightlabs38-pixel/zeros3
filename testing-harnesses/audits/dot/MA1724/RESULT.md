# MA1724 | Reuse exact stock authority fixtures in lightweight native checks

Use the extractor here with MA1653's signing fixture extractor, stock zeros3.go, and the named audit test. It copies exact B5 and authority helper declarations from the same source pin. No substitute codec, journal mock, or production source change. It avoids compiling unrelated tests for an A/B research loop; not a replacement for release or race qualification.

The unchanged LR562 workload ran with the extracted helpers: all 24 fixture/layout/range combinations preserved the input hashes, pack byte totals and estimates; all 576 signed responses were byte-exact. Measured standalone compile and link 18.73 s, peak 1,128,484 KiB. No apples-to-apples full build speedup claimed. Existing benchmark receipts remain valid.
