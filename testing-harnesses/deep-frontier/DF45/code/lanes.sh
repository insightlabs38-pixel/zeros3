#!/bin/sh
# DF45 upgrade timeline, interleaved lanes, REPS repetitions. Lanes: prod (producer identity, default budget),
# exe (executable identity control), off (no plan cache), val<M> (producer identity, M MiB budget, value
# admission), ref<M> (the same budget, DF28 refuse-when-full control).
# usage: lanes.sh OUT TRACE CORPUS BIN RUN REPS "LANES"
OUT=$1 TRACE=$2 CORPUS=$3 BIN=$4 RUN=$5 REPS=$6 LANES=${7:-"prod exe off"}
SCHED="0-3:A,4-6:B,7-8:C,9-10:D,11:A,12-13:A2"
D=$(dirname "$0")
for r in $(seq 1 "$REPS"); do
	for lane in $LANES; do
		case $lane in
		prod) X="" ;;
		exe) X="ZEROS3_PLAN_CACHE_IDENTITY=exe" ;;
		off) X="ZEROS3_PLAN_CACHE=off" ;;
		val*) X="ZEROS3_PLAN_CACHE=${lane#val}" ;;
		ref*) X="ZEROS3_PLAN_CACHE=${lane#ref} ZEROS3_PLAN_CACHE_EVICT=refuse" ;;
		esac
		python3 -I "$D/run_lane.py" "$lane-r$r" "$OUT" "$TRACE" "$CORPUS" "$BIN" "$RUN" "$SCHED" $X || exit 1
		rm -rf "${RUN:?}/$lane-r$r"
	done
done
