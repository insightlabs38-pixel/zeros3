Use exact MA333 source zeros3.go SHA-256 0440acc96dae0b662a2cbe6051722797e9ae1506153fc5d40245a2483bc483f7, and lr182_descriptor_test.go in the same directory. Go 1.27 Linux, GOGC=73, GOMAXPROCS=2, ext4, affinity CPUs 5,6.

    go test -v -count=1 -run '^TestLR182DescriptorExact$' zeros3.go lr182_descriptor_test.go
    go test -run '^$' -fuzz '^FuzzLR182DescriptorParity$' -fuzztime=20s -parallel=2 zeros3.go lr182_descriptor_test.go
    go test -run '^$' -bench '^BenchmarkLR182Decode$' -benchtime=70ms -count=5 zeros3.go lr182_descriptor_test.go

Both non-stock arms reserve up to 32,768 entries only if the input is ≥16 KiB. One counts the compact descriptor's repeated field prefix, one estimates from body length. Exact calibration is stock vs both hints vs repeated stock. These are decoder-local allocations and timings, not full transfer numbers.

For stronger structured mutation coverage also copy lr182_mutation_test.go:

    go test -run '^$' -fuzz '^FuzzLR182SmallMutations$' -fuzztime=20s -parallel=2 zeros3.go lr182_descriptor_test.go lr182_mutation_test.go

Use `python3 code/aggregate.py raw` to calculate per-cell medians and ratios.
