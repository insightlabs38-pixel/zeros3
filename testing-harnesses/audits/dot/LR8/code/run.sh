#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p "$work"/{input,raw}
cd "$work/input"
# Use existing archives only when their audited hashes below match.
while read -r name url; do
  if [[ ! -f "$name.tar.gz" ]]; then
    curl --fail --location --silent --show-error --max-time 120 "$url" -o "$name.tmp"
    mv "$name.tmp" "$name.tar.gz"
  fi
done < "$here/../DATASETS.tsv"
for pair in dev-0:48f26a382e7d17e25d8c103a8df2f68284f38b4a dev-1:133703d6d8a8d7c6c6eccf4218b88877ae15ab36 dev-2:923d85ad260e35c603cdb0a66255267dc7682605; do
  name=${pair%:*}; sha=${pair#*:}
  if [[ ! -f "$name.tar.gz" ]]; then git -C "$repo" archive --format=tar.gz --prefix=repo/ "$sha" > "$name.tar.gz"; fi
done
sha256sum -c "$here/../archive-hashes.txt"
cd "$work"
git -C "$repo" show "$pin:zeros3.go" > zeros3.go
cp "$here"/lr8{,_followup,_attribution}_test.go .
{
 "$go" version
 sha256sum zeros3.go lr8{,_followup,_attribution}_test.go
 "$go" test -c -o lr8.test zeros3.go lr8_test.go lr8_followup_test.go lr8_attribution_test.go
 ./lr8.test -test.v -test.timeout=4m -test.run '^TestLR8(Actual|Caps|ReuseRoom)?$'
} > raw/run.log 2>&1
python3 "$here/summarize.py" raw/run.log
