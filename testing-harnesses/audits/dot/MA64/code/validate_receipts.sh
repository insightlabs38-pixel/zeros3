#!/usr/bin/env bash
set -euo pipefail
sha256sum -c raw/source.sha256
sed -n '94290,94848p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/scope.sha256
for p in stock ids-encode ids-decode layout selected feature-hint feature-exact; do
 f="raw/proof-$p.txt"
 grep -q '^PASS$' "$f"
 cmp <(grep -oE 'MA64[A-Z]+ exact=[a-f0-9]+' raw/proof-stock.txt) <(grep -oE 'MA64[A-Z]+ exact=[a-f0-9]+' "$f")
done
for v in stock feature-hint feature-exact feature-upper; do
 cmp <(grep -oE 'MA64FEAT exact=[a-f0-9]+' raw/proof-stock.txt) <(grep -oE 'MA64FEAT exact=[a-f0-9]+' "raw/realfeat-proof-$v.txt")
done
cmp <(grep -oE 'MA64ESTKEY exact=[a-f0-9]+' raw/proof-estkey-stock.txt) <(grep -oE 'MA64ESTKEY exact=[a-f0-9]+' raw/proof-estkey-estimate-key.txt)
for m in cache fixed realfeat estkey; do python3 code/native_summary.py "$m" | cmp - "raw/$m-pairs.tsv"; done
for m in wire feature; do python3 code/summarize.py "$m" | cmp - "raw/$m-pairs.tsv"; done
printf 'Pin, scope, exact wire, and paired report matrices verified.\n'
