#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
work=$(realpath -m "$3")
export MA22_ARCHIVE=$(realpath "$4")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
pin=923d85ad260e35c603cdb0a66255267dc7682605
printf '%s  %s\n' d010c109cee94d80efe681eab46bdea491ac906bf46583c32e9f0dbb0bd1a594 "$MA22_ARCHIVE" | sha256sum -c -
mkdir -p "$work"
cp "$here"/{variants.py,reference.py,reference_test.go,ma22_test.go,extra_test.go,dense_test.go,roots_extra_test.go,progress.sh,qualify.sh,screen.sh,extra.sh,dense.sh,small.sh,loopback.sh,summarize.py,selected.txt} "$work/"
cd "$work"
git -C "$repo" show "$pin":zeros3.go >base.go.txt
printf '%s  base.go.txt\n' 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 | sha256sum -c -
python3 reference.py
"$(dirname "$go")/gofmt" -w reference_test.go
mkdir -p base all
cp base.go.txt base/zeros3.go
python3 variants.py base.go.txt all/zeros3.go root-filter,root-compact,scan-view,worker-serial,peer-cap,snapshot-uuid,neg-digest
"$(dirname "$go")/gofmt" -w all/zeros3.go
cp ma22_test.go reference_test.go base/
cp ma22_test.go reference_test.go all/
bash screen.sh "$go"
python3 summarize.py base all >screen.tsv
bash extra.sh "$go"
bash dense.sh "$go"
bash progress.sh "$go"
bash small.sh "$go"
git -C "$repo" worktree add --detach "$work/native" "$pin"
cp ma22_test.go reference_test.go native/
(cd native; "$go" test -c -o ../root-base.test .; bash ../qualify.sh ../root-base.test >../qualified-base.log)
(cd native; git apply --check "$here/../patches/selected.stack.patch"; git apply "$here/../patches/selected.stack.patch")
python3 variants.py base.go.txt verify.go.txt "$(cat selected.txt)"
"$(dirname "$go")/gofmt" -w verify.go.txt
cmp native/zeros3.go verify.go.txt
mkdir -p selected; cp native/zeros3.go selected/
cp roots_extra_test.go dense_test.go native/
(cd native; "$go" test -c -o ../root-selected.test .; bash ../qualify.sh ../root-selected.test >../qualified-selected.log)
(cd native; "$go" test -race -count=2 -run "$(bash ../qualify.sh race)" -v .) >race.log
(cd native; "$go" build -trimpath -o ../standalone zeros3.go; "$go" version -m ../standalone >../standalone.log)

bash loopback.sh "$go"
