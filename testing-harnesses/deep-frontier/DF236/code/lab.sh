#!/bin/sh
# DF236 lab and external reader, from the repository root (the repo workload reads this repository's git history).
#   sh testing-harnesses/deep-frontier/DF236/code/lab.sh        -> raw/lab.txt, raw/external_reader.txt
set -eu
cd "$(dirname "$0")/../../../.."
out=testing-harnesses/deep-frontier/DF236/raw
go test -tags df236lab -count=1 -run '^TestDF236Lab$' -v -timeout 40m . | grep -v '^=== RUN' > "$out/lab.txt"
go test -tags df236lab -count=1 -run '^TestDF236ExternalReader$' -v . | grep -v '^=== RUN' > "$out/external_reader.txt"
