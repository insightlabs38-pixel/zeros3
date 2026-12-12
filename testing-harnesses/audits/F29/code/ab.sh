#!/bin/bash
# ab.sh FAM...: H1 protocol (FROZEN.md): A/A lead-in run, then ABABAB; A = ZEROS3_F29_REUSE=0, B = 3, same binary.
export LAB=${LAB:-/home/user/f29reuse.test}
for f in "$@"; do
  ZEROS3_F29_REUSE=0 ./lab.sh ab-a0 default o $f
  for i in 1 2 3; do
    ZEROS3_F29_REUSE=0 ./lab.sh ab-a$i default o $f
    ZEROS3_F29_REUSE=3 ./lab.sh ab-b$i default o $f
  done
done
