#!/usr/bin/env bash
# holdout.sh PIN_BINARY CANDIDATE_BINARY LAB_TEST_BINARY OUT ROUNDS TREE1,TREE2...
set -euo pipefail
pin=$1 cand=$2 lab=$3 out=$4 rounds=$5; shift 5
arms=(pin cand pin2)
for ((r = 0; r < rounds; r++)); do
	for trees in "$@"; do
		for ((i = 0; i < 3; i++)); do
			arm=${arms[$(((i + r) % 3))]}
			bin=$pin txn=0
			[ "$arm" = cand ] && bin=$cand txn=1
			LAB_BIN=$bin LAB_ARM=$arm LAB_TXN=$txn LAB_TREES=$trees "$lab" -test.run '^TestDF188Lab$' -test.v | grep -a '^{\|FAIL\|_test.go' | tee -a "$out"
		done
	done
done
