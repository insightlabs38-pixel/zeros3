# LR129 reproduction
Use MA194 source hash
`cef074bd5793b1fa217806b9106cfe3532fe10c318b5f237e66446a150438cbd`.
The first lab uses only the ordinary engine and Go tests, and no
external dependencies. Use LR125's scratch go.mod or an equivalent
minimal Go 1.27 module. Copy lr129_test.go.txt as a Go test file,
then vary LR129_N and LR129_SEED from raw receipts.

For the reference phase, separately check out the pinned public
FastFilter/xorfilter source from raw/reference.commit. Add these
lines to the scratch-only go.mod with the appropriate local path:

```text
require github.com/FastFilter/xorfilter v0.0.0
replace github.com/FastFilter/xorfilter => /path/to/reference
```

Replace lr129_test.go with reference_test.go.txt (or
warm_reference_test.go.txt), never both. Then build and run:

```bash
GOMAXPROCS=2 go test -c -o ./filters.test
LR129_N=1048576 LR129_SEED=931415 GOMAXPROCS=2 taskset -c 2,3 \
  ./filters.test -test.v -test.run '^TestLR129Panel$'
```

The warm variant has TestLR129BuilderOwnership. Retention is
fingerprints/block bytes only; allocations are distinct from RSS.
The archive contains per-build, query, failure and merge receipts.
