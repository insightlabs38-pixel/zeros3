#!/bin/sh
# h50 (FROZEN.md; h50b: H50_SEEDOFF=3000 H50_H5=1 H50_R7SEED=9700): 3 reps of the signed-HTTP purge confirmation, then R7. Run from the repository root.
# usage: code/h50.sh OUTDIR SCRATCH
set -e
O=$(realpath -m "$1"); S=$(realpath -m "$2"); D=testing-harnesses/deep-frontier/DF50
mkdir -p "$O"
cp $D/code/zeros3_df50h_test.go.txt zeros3_df50h_test.go
trap 'rm -f zeros3_df50h_test.go' EXIT
go test -c -o "$S/h50.test" . && sha256sum zeros3.go "$S/h50.test" $D/code/zeros3_df50h_test.go.txt > "$O/identity.txt"
go version >> "$O/identity.txt"; nproc >> "$O/identity.txt"
for r in 0 1 2; do
  (cd "$S" && ZEROS3_DF50_H=1 ZEROS3_DF50_REP=$r ZEROS3_DF50_SEEDOFF=${H50_SEEDOFF:-0} ZEROS3_DF50_H5=${H50_H5:-} ZEROS3_DF50_OUT="$O/rep$r.json" GOMAXPROCS=4 \
    ./h50.test -test.run '^TestDF50H$' -test.count=1 -test.v -test.timeout 90m) > "$O/rep$r.log" 2>&1 || echo "rep $r FAILED" >> "$O/identity.txt"
done
rm -f zeros3_df50h_test.go
DF50_SEED=${H50_R7SEED:-9400} sh $D/code/stale_table.sh "$S/r7" "$O/r7"
