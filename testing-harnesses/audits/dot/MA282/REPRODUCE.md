Start from the exact MA281-selected DF46 overlay with zeros3.go SHA-256 83305bb7cc42ff0e1e3d17320d6071176224082ac4e7dd3e8ad949632fa3621b. Apply observation-only.patch with git apply; the resulting source hash is 5b7ecdaaa603400ba9830e6f1bb3ac44571280e03cb015095346edb66fae05ad. Copy code/ma282_cohorts_test.go alongside. The observation hook counts request and candidate record membership; it does not change fsync, lookup, publication or file layout, but adds a mutex and memory traffic. Run on a local ext4 scratch directory using Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOGC=73. For p in 1, 2, 4, run with GOMAXPROCS=$p and affinity 0–3:

    go test -count=2 -v -run '^TestMA282NativeSegmentCohortSizes$' zeros3.go ma282_cohorts_test.go > p$p.log

The initial pilot at P=2 is excluded from aggregated percentages. Run the same test at P=2 with -race -count=1 separately; do not merge those instrumented groups into the table. Calculate summary.tsv using Python 3:

    python code/summarize.py raw/p1.log raw/p2.log raw/p4.log

Order and wide share are scheduler dependent. Checks that remain exact include successful commits, every input SHA-256, and exactly 512 request memberships in each fresh-store cohort. See raw logs for actual setup outputs.
