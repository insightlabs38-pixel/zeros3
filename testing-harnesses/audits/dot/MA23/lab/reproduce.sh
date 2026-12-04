#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p "$work"
cp "$here"/{variants.py,reference.py,ma23_test.go,followup_test.go,screen.sh,isolate.sh,budgeted.sh,fetch-bounded.sh,followup.sh,summarize.py,fixed_summary.py,selected-profile.sh,qualify.sh,selected.txt} "$work/"
cd "$work"
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
printf '%s  base.go.txt\n' 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 | sha256sum -c -
python3 reference.py
"$(dirname "$go")/gofmt" -w reference_test.go
mkdir -p base all
cp base.go.txt base/zeros3.go
python3 variants.py base.go.txt all/zeros3.go local-plan,remote-plan,size-work,digest-only,fetch-match,fetch-pool,budget-fast,frame-classes
"$(dirname "$go")/gofmt" -w all/zeros3.go
cp ma23_test.go reference_test.go base/
cp ma23_test.go reference_test.go all/
bash screen.sh "$go"
python3 summarize.py base all >screen.tsv
bash isolate.sh "$go"
bash budgeted.sh "$go"
bash fetch-bounded.sh "$go"
bash followup.sh "$go"
python3 fixed_summary.py fixed.tsv >fixed-median.tsv
git -C "$repo" worktree add --detach "$work/native" "$pin"
cp ma23_test.go reference_test.go native/
(cd native; "$go" test -c -o ../root-base.test .; bash ../qualify.sh ../root-base.test >../qualified-base.log)
(cd native; git apply --check "$here/../patches/selected.stack.patch"; git apply "$here/../patches/selected.stack.patch")
python3 variants.py base.go.txt verify.go.txt "$(cat selected.txt)"
"$(dirname "$go")/gofmt" -w verify.go.txt
cmp native/zeros3.go verify.go.txt
(cd native; "$go" test -c -o ../root-selected.test .; bash ../qualify.sh ../root-selected.test >../qualified-selected.log)
(cd native; "$go" test -race -count=2 -run "$(bash ../qualify.sh race)" -v .) >race.log
(cd native; "$go" build -trimpath -o ../standalone zeros3.go; "$go" version -m ../standalone >../standalone.log)
mkdir -p native-selected
cp native/zeros3.go ma23_test.go reference_test.go native-selected/
(cd native-selected; "$go" test -c -o ../selected.test zeros3.go ma23_test.go reference_test.go)
for i in 0 1 2 3 4;do
    for a in $(if ((i%2));then echo 'selected base';else echo 'base selected';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA23(LocalPlan|Descriptor|Budget|Fetch|Relay|RemotePlan)' -test.benchmem -test.benchtime=95ms >"final-$a.$i.bench"
    done
done
python3 summarize.py final-base final-selected >selected.tsv

mkdir -p selected; cp native/zeros3.go selected/
bash selected-profile.sh "$go"
