# Reproduce LR130
Use selected MA194 (SHA-256
`cef074bd5793b1fa217806b9106cfe3532fe10c318b5f237e66446a150438cbd`).
Copy the LR125 Go module, the LR127 Store shim and MA195's
ma195_test.go.txt to a new scratch directory as Go files. Choose
exactly one of the three LR130 test files and rename it lr130_test.go:
the active checkpoint's file is the base matrix, analytic_test.go.txt
adds the Poisson/geometry screen, envelope_test.go.txt replay tests a
terminal capacity shape. Run Go 1.27 pinned to two available CPUs:

```bash
GOMAXPROCS=2 go test -c -o ./budget.test
LR130_N=1048576 LR130_SEED=369821 LR130_SHAPE=deep GOMAXPROCS=2 \
  taskset -c 4,5 ./budget.test -test.v -test.run '^TestLR130Budget$'
```

Use deep and shallow shapes in the analytic file, and LR130_GROWTH
front/middle/alternating for the envelope file. TestLR130Geometry is
in the analytic file. The 40-step Python screen runs independently:
`python3 code/geometry_envelope.py`. Exact tested labels and the
raw per-repetition counts are in the receipts archive.
