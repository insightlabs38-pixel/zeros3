#!/usr/bin/env bash
set -euo pipefail
g=$1
mkdir -p budgeted
python3 variants.py base.go.txt budgeted/zeros3.go frame-budgeted
"$(dirname "$g")/gofmt" -w budgeted/zeros3.go
cp ma23_test.go reference_test.go budgeted/
# This arm increases tiny-buffer slots, but preserves the previous
# exact aggregate idle byte ceiling. Only its test count gate changes.
sed -i 's/count > maxBulkWorkers+1/count > 2*maxBulkWorkers/' budgeted/ma23_test.go
(cd budgeted; "$g" test -c -o ../budgeted.test zeros3.go ma23_test.go reference_test.go)
./budgeted.test -test.run '^TestMA23(FrameAllocator|SignedRelay)$' -test.v >budgeted.log
for i in 0 1 2 3 4;do
    for a in $(if ((i%2));then echo 'budgeted dual base';else echo 'base dual budgeted';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA23(Frames|Relay)' -test.benchmem -test.benchtime=125ms >"budgeted-$a.$i.bench"
    done
done
python3 summarize.py budgeted-base budgeted-budgeted >budgeted.tsv
python3 summarize.py budgeted-base budgeted-dual >budgeted-dual.tsv
