#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
work=$(realpath -m "$3")
export MA21_INPUT=$(realpath "$4")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
pin=923d85ad260e35c603cdb0a66255267dc7682605
printf '%s  %s\n' d010c109cee94d80efe681eab46bdea491ac906bf46583c32e9f0dbb0bd1a594 "$MA21_INPUT" | sha256sum -c -
mkdir -p "$work"
cp "$here"/{variants.py,ma21_test.go,reference_test.go,batch_test.go,shim_test.go,batch.sh,ablate.sh,compare.sh,qualify.sh,summarize.py,selected.txt,first-stack.txt,budget.sh,budget_test.go,wait-direct.sh} "$work/"
cd "$work"
git -C "$repo" show "$pin":zeros3.go >base.go.txt
printf '%s  base.go.txt\n' 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 | sha256sum -c -
git -C "$repo" worktree add --detach "$work/native" "$pin"
cp ma21_test.go reference_test.go native/
(cd native; "$go" test -c -o ../base.test .)
cp base.go.txt zeros3.go
bash qualify.sh ./base.test >qualified-base.log
all=upload-prefix,remote-sum,remote-dir,range-dec,door-mask,skip-copy,pipe-q,pipe-one,stream-write,small-wait
python3 variants.py base.go.txt native/zeros3.go "$all"
"$(dirname "$go")/gofmt" -w native/zeros3.go
(cd native; "$go" test -c -o ../all.test .)
./all.test -test.v -test.run '^TestMA21' >own-all.log
for i in 0 1 2 3 4; do
    for a in $(if ((i%2==0));then printf 'base all';else printf 'all base';fi); do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA21' -test.benchtime=80ms -test.benchmem >"$a.$i.bench"
    done
done
python3 summarize.py base all >screen.tsv
mkdir -p batch-base batch
cp base.go.txt batch-base/zeros3.go
python3 variants.py base.go.txt batch/zeros3.go batch-query
"$(dirname "$go")/gofmt" -w batch/zeros3.go
bash batch.sh "$go"
python3 summarize.py batch-base batch >batch.tsv
bash ablate.sh "$go"
for arm in dir sum queue single; do python3 summarize.py base "$arm" >"$arm.tsv"; done
bash wait-direct.sh "$go"
bash budget.sh "$go"
python3 variants.py base.go.txt native/zeros3.go "$(cat first-stack.txt)"
"$(dirname "$go")/gofmt" -w native/zeros3.go
cp batch_test.go native/
(cd native; "$go" test -c -o ../selected.test .; bash ../qualify.sh ../selected.test >../qualified-selected.log)
bash compare.sh
cp selected.tsv first-stack.tsv
python3 variants.py base.go.txt native/zeros3.go "$(cat selected.txt)"
"$(dirname "$go")/gofmt" -w native/zeros3.go
(cd native; "$go" test -c -o ../final.test .; bash ../qualify.sh ../final.test >../qualified-final.log)
(cd native; "$go" test -race -count=2 -run '^Test(MA21|P2_PipeReaderCloseSemantics|P2_ChunkCacheBoundedAndScanResistant|FB08NativeResumeWaitsForMatchingStream|DF22RemoteOffloadReadRecallCollect)$|^TestMA21' -v .) >race.log
(cd native; "$go" build -trimpath -o ../standalone zeros3.go; "$go" version -m ../standalone >../standalone.log)
