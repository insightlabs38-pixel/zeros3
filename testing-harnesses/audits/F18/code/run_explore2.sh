#!/bin/bash
# F18 post-H2 addition (exploratory, not ruled on): level start on the whole dev store, where esb-elf's partition
# sits among all other dev objects. Same binary and settings as run_explore.sh's whole-store lanes.
cd "$(dirname "$0")/.."
set -u
G=bin/zeros3-gate
RT="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_READ_REPEAT=3,GOMEMLIMIT=off,F18_KEEP_STDERR=1"
code/run_matrix.sh $G stores/dev-ingest raw/explore.jsonl "d:lstart|$RT,F18_SPLIT=dev,ZEROS3_F18_LEVELSTART=1|" \
  "d:addroot+lstart|$RT,F18_SPLIT=dev,ZEROS3_F18_ADDROOT=1,ZEROS3_F18_LEVELSTART=1|"
echo "EXPLORE2-DONE $(date -u +%T)"
