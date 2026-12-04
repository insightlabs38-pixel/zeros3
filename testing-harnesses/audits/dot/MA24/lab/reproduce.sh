#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
scratch=$(realpath -m "$3")
archive=$(realpath "$4")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p "$scratch"
cd "$scratch"
cp "$here"/* .
export GOCACHE="$PWD/cache" GOMAXPROCS=4
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
[[ "$(sha256sum base.go.txt | cut -d' ' -f1)" == 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 ]]
[[ "$(sha256sum "$archive"|cut -d' ' -f1)" == d010c109cee94d80efe681eab46bdea491ac906bf46583c32e9f0dbb0bd1a594 ]]
"$go" version |grep -q ' go1.27.0 '
python3 project_paths.py "$archive" project-paths.txt
sha256sum -c project-paths.sha256
bash build.sh "$go" stock selected skip sparse hash single other
bash screen.sh
bash native.sh "$repo" "$go" build
bash native.sh "$repo" "$go" screen
python3 summary.py >screen.tsv
python3 summaries_extra.py authority >authority.tsv
bash second.sh "$go"
python3 second_summary.py >second.tsv
python3 summaries_extra.py resident >resident.tsv
flags=hash,single,repair,sparse,orderedfold
bash patches.sh "$repo" "$go" "$flags"
cmp patches/selected.stack.patch "$here/../patches/selected.stack.patch"
bash select.sh "$repo" "$go" "$flags"
bash scale.sh "$go" >million-wire.txt
bash cumulative.sh "$repo" "$go" "$here/../.."
