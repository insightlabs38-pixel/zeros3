#!/bin/sh
# lab.sh PIN_TREE CANDIDATE_TREE DATA OUT PART: runs the lab binaries (./lab in each tree, built with go test -c -o lab . after
# lab_common_test.go.txt, for the candidate also lab_new_test.go.txt, was copied there as a _test.go file) in interleaved rounds.
# DATA has rev01, rev02, ...: README.md, owid-co2-codebook.csv and owid-co2-data.csv of commits 94f1687 8903c50 fa25c80 5dea2d0 db7e13b
# c67340b a569ebb a499dd3 382ee6c e830f09 of https://github.com/owid/co2-data. Every line of OUT is one process.
pin=$1; new=$2; export LAB_DATA=$3; out=$4
run() { (cd "$1" && LAB_ARM=$2 ./lab -test.run "^TestLab246$3\$" -test.timeout 5m | grep -E '^LAB |FAIL|_test.go' | sed 's/^LAB //') >> "$out"; }
case $5 in
revisions) run "$pin" pin-steps Revisions; run "$new" new-steps Revisions; run "$new" new-txn Revisions; run "$pin" pin-steps-again Revisions ;;
settled) export LAB_SETTLE=1; run "$pin" settled-pin-steps Revisions; run "$new" settled-new-txn Revisions ;;
looks) export LAB_LOOK=1; run "$pin" look-pin-steps Revisions; run "$new" look-new-txn Revisions ;;
batches) run "$pin" pin Batches; run "$new" new Batches; run "$pin" pin-again Batches ;;
micro) run "$new" new Roots; run "$new" new Contended; run "$new" new Opens ;;
esac
