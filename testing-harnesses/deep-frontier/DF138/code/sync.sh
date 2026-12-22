#!/bin/bash
# sync.sh ARM: copy the engine and its tests from the repo into the lab tree and build $S/ARM.test
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad; cd $S/t138
cp /home/user/zeros3/zeros3.go .; cp /home/user/zeros3/zeros3_df138_test.go . 2>/dev/null
python3 $S/lab/mklab.py .; cp $S/lab/zeros3_df138dump_test.go $S/lab/zeros3_df138pair_test.go $S/lab/zeros3_df138trace_test.go $S/lab/zeros3_df138read_test.go $S/lab/zeros3_df138real_test.go $S/lab/zeros3_df138pins_test.go $S/lab/zeros3_df138canon_test.go .
go test -c -tags df129lab -o $S/$1.test . 2>&1 | head -20
