#!/bin/bash
set -eu
export CASES='bulk/0/1/60 exe/0/1/40 exe/8192/4/64'
for w in '2 1024 8' '1 1024 8' '2 256 8' '2 1024 2' '2 1024 8'; do
  read -r ZEROS3_PIPE_WORKERS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB <<< "$w"
  export ZEROS3_PIPE_WORKERS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB
  echo "workers/KiB/inflightMiB $w"
  "$1" -test.run '^TestAstraLab$'
done
