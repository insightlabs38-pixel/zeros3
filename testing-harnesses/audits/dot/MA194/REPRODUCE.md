# Reproduce MA194
Start from MA193 engine SHA-256
`fb8be2309f4e88cbabd8af727b0c756aa8486c9d190a60d841218158c42d9fa8`.
Use the LR125 Go module and LR127 Store shim in isolated scratch dirs.
Apply selected.patch to one copy and add ma194_test.go.txt as Go.
The rotation assertion test in code/ is candidate-only. Build both
minimal test binaries. Verify the temporary filesystem is ext4:

```bash
export TMPDIR=/path/to/ext4/private-scratch
mkdir -p "$TMPDIR"; df -T "$TMPDIR"
GOMAXPROCS=2 MA194_TARGET_KIB=1024 MA194_COUNT=32 MA194_SHAPE=one-new MA194_MODE=0 \
    taskset -c 4,5 ./base.test -test.v -test.run '^TestMA194Batch$'
GOMAXPROCS=2 MA194_TARGET_KIB=1024 MA194_COUNT=32 MA194_SHAPE=one-new MA194_MODE=3 \
    taskset -c 4,5 ./candidate.test -test.v -test.run '^TestMA194Batch$'
```

The labels do not alter either benchmark binary. Shapes: all-known,
one-new, mixed, novel and over-cap. Use 32,768 KiB / 24 rows for the
stock-target controls. The earlier lab generator uses real mode switches
0/1/2/3 for allocation and rotation ablations. Native tests use the
frozen full test tree with the MA192 scratch compatibility shim and
the exact regex in raw/qualification.txt.
