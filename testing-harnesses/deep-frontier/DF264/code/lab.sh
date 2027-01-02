#!/bin/bash
# lab.sh LAB STORES OUT: the measurements of raw/lab.txt. LAB: go test -tags df264lab -c; STORES: a directory of stores made by TestDF264Load (google, roads, epinions, lj) of SNAP's web-Google, roadNet-PA, soc-Epinions1,
# soc-LiveJournal1, edges as "from to weight" with a made-up weight of 1 to 1000.
run() { ZEROS3_DF264_STORE=$S/$g ZEROS3_DF264_ASK="$1" $L -test.timeout 30m -test.run "TestDF264Run$" | grep ' ms ' | sed -E 's/"way":"([a-z]+)","workers":([0-9]+),/\1, \2 workers, /; s/"memory":[0-9]+//; s/"(partitions|kept_partitions)":[0-9]+,//g'; }
L=$1 S=$2
for g in google roads; do
echo "== $g, warm: ms least .. median of turns (the same twice: A/A)"
run 'weak 0 7 {"algorithm":"weak"}
weak-again 0 7 {"algorithm":"weak"}
weak-keys 16 5 {"algorithm":"weak"}
strong 0 5 {"algorithm":"strong"}
strong-again 0 5 {"algorithm":"strong"}
strong-passes 1 3 {"algorithm":"strong"}
strong-reread 9 2 {"algorithm":"strong"}
levels 0 5 {"algorithm":"levels","sources":[0]}
levels-reread 8 3 {"algorithm":"levels","sources":[0]}
levels-both-push 2 5 {"algorithm":"levels","sources":[0],"direction":"both"}
levels-both-pull 4 3 {"algorithm":"levels","sources":[0],"direction":"both"}
levels-both 0 5 {"algorithm":"levels","sources":[0],"direction":"both"}
levels-4 0 5 {"algorithm":"levels","sources":[0],"depth":4}
distances 0 5 {"algorithm":"distances","sources":[0],"weight":"w"}
distances-1bound 400000 2 {"algorithm":"distances","sources":[0],"weight":"w"}
rank 0 5 {"algorithm":"pagerank"}
rank-again 0 5 {"algorithm":"pagerank"}
rank-keys 16 3 {"algorithm":"pagerank"}
rank-coded 32 5 {"algorithm":"pagerank"}
rank-reread 8 1 {"algorithm":"pagerank"}
rank-1worker 0 2 {"algorithm":"pagerank","workers":1}
rank-weights 0 3 {"algorithm":"pagerank","weight":"w"}
count3 0 5 {"algorithm":"multiply","sources":[0],"semiring":"count","steps":3}'
echo "== $g, caches emptied before each"
export COLD=1
run 'weak 0 3 {"algorithm":"weak"}
weak-keys 16 3 {"algorithm":"weak"}
rank 0 3 {"algorithm":"pagerank"}'
unset COLD
ZEROS3_DF264_STORE=$S/$g $L -test.run "TestDF264Floats$" | grep steps
ZEROS3_DF264_STORE=$S/$g $L -test.run "TestDF264Keep$" | grep create
done
g=lj; echo "== $g (held out): 4,847,571 vertices, 68,993,773 edges"
run 'weak 0 2 {"algorithm":"weak","memory":2000000000}
weak-keys 16 2 {"algorithm":"weak","memory":2000000000}
strong 0 2 {"algorithm":"strong","memory":2000000000}
levels 0 2 {"algorithm":"levels","sources":[0],"memory":2000000000}
rank 0 2 {"algorithm":"pagerank","memory":2000000000}
rank-500MB 0 2 {"algorithm":"pagerank","memory":500000000}
rank-350MB 0 1 {"algorithm":"pagerank","memory":350000000}'
