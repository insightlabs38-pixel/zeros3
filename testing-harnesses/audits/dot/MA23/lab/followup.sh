#!/usr/bin/env bash
set -euo pipefail
g=$1
for spec in f-base:none f-dual:frame-dual f-budgeted:frame-budgeted f-work:size-work;do
    a=$(cut -d: -f1 <<<"$spec")
    mode=$(cut -d: -f2 <<<"$spec")
    mkdir -p "$a"
    python3 variants.py base.go.txt "$a/zeros3.go" "$mode"
    "$(dirname "$g")/gofmt" -w "$a/zeros3.go"
    cp ma23_test.go reference_test.go followup_test.go "$a/"
    if [[ "$a" == f-budgeted ]]; then sed -i 's/count > maxBulkWorkers+1/count > 2*maxBulkWorkers/' "$a/ma23_test.go";fi
    (cd "$a"; "$g" test -c -o "../$a.test" zeros3.go ma23_test.go reference_test.go followup_test.go) >"build-$a.log" 2>&1
done
printf 'arm\tgc\trep\tp50_ns\tp95_ns\tgc_cycles\tpause_ns\tbytes_allocated\tallocations\tidle_bytes\n' >fixed.tsv
for gc in 100 off;do
    for rep in 0 1 2;do
        for a in $(if ((rep%2));then echo 'f-budgeted f-dual f-base';else echo 'f-base f-dual f-budgeted';fi);do
            GOGC="$gc" ./"$a.test" -test.run '^TestMA23FixedRelayProfile$' -test.v >"fixed-$gc-$a-$rep.log"
            awk -F, -v a="$a" -v gc="$gc" -v rep="$rep" '/^PROFILE,/{print a "\t" gc "\t" rep "\t" $2 "\t" $3 "\t" $4 "\t" $5 "\t" $6 "\t" $7 "\t" $8}' "fixed-$gc-$a-$rep.log" >>fixed.tsv
        done
    done
done
for i in 0 1 2 3 4;do
    for a in $(if ((i%2));then echo 'f-work f-base';else echo 'f-base f-work';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA23SparseUpload' -test.benchmem -test.benchtime=100ms >"sparse-$a.$i.bench"
    done
done
python3 summarize.py sparse-f-base sparse-f-work >sparse.tsv
