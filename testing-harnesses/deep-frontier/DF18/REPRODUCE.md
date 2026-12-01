# Reproduce DF18

Linux, Go 1.27.0 (go.mod), 4 CPUs, 15 GiB RAM, about 8 GB of free
scratch space for the 32M population. Generated stores stay outside Git.

```sh
df=testing-harnesses/deep-frontier/DF18
work=/tmp/df18; mkdir -p $work/raw
go test -c -o $work/df18.test .

# Fast correctness (also part of ordinary go test): exact equivalence with
# the native locator, readers during merge/swap, crash before publish,
# damaged row, damaged resident section, stale run, purge, hostile prefixes.
go test -race -count=1 -run '^TestDF18Runs' .

# A. native scale curve, one process per population (canonical, DF14
# ordinals, native ingest+retire). Then the run prototype on a fresh fixture.
for n in 1048576 4194304 16777216 33554432; do
  ZEROS3_DF18_DIR=$work/s$n ZEROS3_DF18_RECORDS=$n ZEROS3_DF18_PROFILES=canonical,ordinals,ingest \
    $work/df18.test -test.run '^TestDF18Scale$' -test.v -test.timeout=90m > $work/raw/scale-$n.log
  rm -rf $work/s$n
  ZEROS3_DF18_DIR=$work/s$n ZEROS3_DF18_RECORDS=$n ZEROS3_DF18_PROFILES=runs \
    $work/df18.test -test.run '^TestDF18Scale$' -test.v -test.timeout=90m > $work/raw/runs-$n.log
  rm -rf $work/s$n
done

# Bounded memory (root, cgroup v1): build once, then open inside a limit.
ZEROS3_DF18_DIR=$work/keep32 ZEROS3_DF18_RECORDS=33554432 ZEROS3_DF18_PROFILES=runs ZEROS3_DF18_LOOKUPS=50000 \
  $work/df18.test -test.run '^TestDF18Scale$' -test.v > $work/raw/keep32-build.log
for lane in "1024 runs-lookup" "384 runs-lookup" "1024 canonical"; do
  set -- $lane; cg=/sys/fs/cgroup/memory/df18-$1-$2; mkdir -p $cg
  echo $(($1<<20)) > $cg/memory.limit_in_bytes
  sh -c "echo \$\$ > $cg/cgroup.procs; exec env ZEROS3_DF18_DIR=$work/keep32 ZEROS3_DF18_RECORDS=33554432 \
    ZEROS3_DF18_PROFILES=$2 ZEROS3_DF18_LOOKUPS=50000 $work/df18.test -test.run '^TestDF18Scale\$' -test.v" \
    > $work/raw/bounded-m$1-$2.log; echo "exit $? oom: $(grep oom_kill $cg/memory.oom_control)"
done

# C. authentic admission (downloads ~250 MB; verifies every SHA-256)
python3 -I $df/fetch.py $work/corpus
ZEROS3_DF18_CORPUS=$work/corpus $work/df18.test -test.run '^TestDF18Admission$' -test.v > $work/raw/admission.log

python3 -I $df/summarize.py $work/raw   # writes raw/summary.tsv and the model check
```

`ZEROS3_DF18_LOOKUPS`, `ZEROS3_DF18_INGEST`, `ZEROS3_DF18_PACK_RECORDS` and
`ZEROS3_DF18_DUP_PERMILLE` override the descriptor in `workload.json`. The
`ingest` and `runs` profiles add packs to the fixture, so run them last.
