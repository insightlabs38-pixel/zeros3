#!/bin/bash
# The lab runs of DF148. Copy zeros3_df148lab_test.go.txt (and, for this engine, zeros3_df148knobs_test.go.txt) to a checkout's root as
# _test.go files and build with `go test -tags df148lab -c`. Workloads: F46's builders (audit/f46-typed-roots-sparse-volume,
# testing-harnesses/audits/F46/code; ext_arms.py there runs qcow2 and raw copies). SCRATCH must be on the disk under test.
#   run.sh trace LAB_BINARY WORKLOAD_DIR ARM [KNOBS]      ARM: vol:4096:64:4096, blk:65536, blk:4194304
#   run.sh scale LAB_BINARY GIB WRITES block|slab [KNOBS]  200 commits of WRITES random blocks on a full volume
#   run.sh mark LAB_BINARY GIB block|slab [KNOBS]          block fill on this engine: KNOBS=ext=0, as the pin has it
#   run.sh share LAB_BINARY IMAGE1:IMAGE2 TREE2
# One JSON line per run is added to $OUT.
export F46_OUT=${OUT:?} F46_SCRATCH=${SCRATCH:?} F46_ARM=lab; what=$1 lab=$2; shift 2
case $what in
trace) F46_WL=$1 F46_ARM=$2 DF148_KNOBS=$3 "$lab" -test.run '^TestDF148Lab$' -test.timeout 0 ;;
scale) F46_SCALE=$1 F46_COMMIT=$2 F46_FILL=$3 DF148_KNOBS=$4 F46_PER=256 F46_SCALE_ARM=vol:4096:64:4096 "$lab" -test.run '^TestDF148ScaleLab$' -test.timeout 0 ;;
mark) F46_SCALE=$1 F46_FILL=$2 DF148_KNOBS=$3 F46_PER=256 TMPDIR=$SCRATCH "$lab" -test.run '^TestDF148MarkLab$' -test.timeout 0 ;;
share) F46_IMAGES=$1 F46_TREE=$2 "$lab" -test.run '^TestDF148ShareLab$' -test.timeout 0 ;;
esac
