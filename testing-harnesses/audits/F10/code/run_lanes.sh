#!/bin/sh
# F10 lifecycle lanes: one lane at a time on an otherwise idle VM.
# usage: run_lanes.sh TESTBIN CORPUS OUTDIR SRC_TREE LANE...
# TESTBIN is the package test binary built from SRC_TREE with
# code/zeros3_f10_lifecycle_linux_test.go copied in. SRC_TREE supplies
# testing-harnesses/deep-frontier/DF20/fixtures.tsv and run.py (receipts).
set -eu
bin=$1 corpus=$2 out=$3 src=$4
shift 4
mkdir -p "$out"
fam=typescript-js,mime-json
for lane in "$@"; do
	case $lane in
	retain)      env="ZEROS3_F10_KEEP=0 ZEROS3_F10_QUIET=2" ;;
	retain-off)  env="ZEROS3_F10_KEEP=0 ZEROS3_F10_QUIET=2 ZEROS3_PLAN_CACHE=off" ;;
	churn)       env="ZEROS3_F10_KEEP=2 ZEROS3_F10_QUIET=2 ZEROS3_F10_UPGRADE=6 ZEROS3_F10_REOPEN=9" ;;
	churn-off)   env="ZEROS3_F10_KEEP=2 ZEROS3_F10_QUIET=2 ZEROS3_F10_UPGRADE=6 ZEROS3_F10_REOPEN=9 ZEROS3_PLAN_CACHE=off" ;;
	churn-b8)    env="ZEROS3_F10_KEEP=2 ZEROS3_F10_QUIET=2 ZEROS3_F10_UPGRADE=6 ZEROS3_F10_REOPEN=9 ZEROS3_PLAN_CACHE=8" ;;
	churn-b24)   env="ZEROS3_F10_KEEP=2 ZEROS3_F10_QUIET=2 ZEROS3_F10_UPGRADE=6 ZEROS3_F10_REOPEN=9 ZEROS3_PLAN_CACHE=24" ;;
	*) echo "unknown lane $lane" >&2; exit 2 ;;
	esac
	tag=$lane${TAG:+-$TAG}
	rm -f "$out/$tag.jsonl"
	(cd "$src" && env ZEROS3_F10_ROOT="$corpus" ZEROS3_F10_SET=dev ZEROS3_F10_FAMILIES=$fam ZEROS3_F10_OUT="$out/$tag.jsonl" $env \
		python3 -I testing-harnesses/deep-frontier/DF20/run.py "$out/receipts.jsonl" "$out/$tag.log" -- \
		"$bin" -test.run '^TestF10Lifecycle$' -test.v -test.timeout 3h) || echo "lane $tag FAILED" >&2
done
