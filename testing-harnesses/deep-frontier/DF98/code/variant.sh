#!/usr/bin/env bash
# variant.sh OUT 'sed-expr'...: build zeros3 from the working tree with the
# given control-variable defaults replaced (e.g. 's/remoteHedge            = 3/remoteHedge            = 0/').
set -eu
OUT=$1; shift; T=$(mktemp -d); cp /home/user/zeros3/go.mod /home/user/zeros3/zeros3.go "$T/"
for e in "$@"; do before=$(md5sum <"$T/zeros3.go"); sed -i "$e" "$T/zeros3.go"; [ "$before" != "$(md5sum <"$T/zeros3.go")" ] || { echo "no change: $e" >&2; exit 1; }; done
(cd "$T" && go build -o "$OUT" .); rm -rf "$T"
