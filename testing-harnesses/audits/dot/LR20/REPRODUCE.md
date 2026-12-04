# Reproduce LR20

Use Linux amd64, Go 1.27.0, Python 3 and disposable native tests. Sibling audit folders are paths relative to this report. For the frozen DF33 experiment, take zeros3.go and go.mod from 0905867a182544959692acbef8fc6bce9179aab8. Apply MA29/patches/final.patch and LR19/patches/compact-root-after-ma29.patch in that order, then use MA30/code/variants.py and gofmt to apply `rangebuf,onehint,hitlen,cache-account,sql-page,sql-node,sql-small,car-late-index,car-slice,car-geometry,car-sparse,car-eager,borrow-last,borrow-virtual`. Check the frozen engine SHA-256: 7d4e9b8e6ec5ee4d4061332316ddb9874d5e6621bda37c14d59b7696ddd26842.

Copy LR20/code into scratch adjacent to that file and go.mod. Generate/confirm clean candidate source with `mkdir -p variants raw; git apply --check /audit/path/LR20/patches/sized.patch` on the frozen source. Run `python3 stream.py zeros3.go variants/sized.go sized; gofmt -w variants/sized.go`; repeat with reuse and reuse2 and check they match separately applied diffs. For the newer pin generate `variants/df37-sized.go` from untouched d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356 zeros3.go with the same sized generator and gofmt, and check `df37-sized.patch` against that checkout, not the frozen DF33 stack.

    bash run-lab.sh
    bash run-native.sh /scratch/DF33-root /scratch/MA30 /scratch/LR19/native-fixtures/wide
    bash df37-check.sh /scratch/MA30 /scratch/DF37-root /scratch/LR19/native-fixtures/wide
    bash race-reuse.sh /scratch/DF33-root /scratch/MA30 /scratch/LR19/native-fixtures/wide
    python3 summarize.py native > raw/native-metrics.tsv
    python3 summarize.py df37 > raw/df37-metrics.tsv

Native test packages are assembled from the corresponding Git SHA’s Go files plus go.mod. Use LR19 and MA30's existing code and test runners to create the packed fixture trees before timing: LR19 `TestLR19MakeFixtures` (four and 140 descriptors) and MA30 `TestMA30MakeFixtures` (CAR and SQLite), including `python3 fixture.py field.db` in the MA30 workspace. Reuse these same physical stores across arms; the runners perform no production writes. Check the fixture receipts against `raw/rebuilt-fixtures.log` and `raw/sqlite-rebuilt.log`. One source payload is identified as SQLite 3.53.1; byte identity may vary with that external generator's version.

Normal whole structured GET is a CDC negative control, not proof of exercising the representation path. Forced whole replay is explicitly labeled and uses the existing internal replay hook after signed authentication. All range/whole lanes assert route counters. Loopback uses real HTTP; Handler exercises the same production handler without socket/TLS costs. Alternating five short runs use Go RunParallel with GOMAXPROCS=4 and a single repeated workload per cell. They report total allocated bytes, not RSS. No production concurrency or cross-machine latency claim.
