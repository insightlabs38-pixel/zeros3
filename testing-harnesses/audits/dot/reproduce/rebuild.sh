#!/usr/bin/env bash
set -euo pipefail
# Usage: rebuild.sh EXACT-MA591-WORK-DIR AUDIT-DOT-DIR PRODUCER-GUARD-BINARY
# Requires go1.27.0 on PATH. The work dir is expendable scratch; overlays and guard are read-only.
dev=$(realpath "$1");repo=$(realpath "$2");guard=$(realpath "$3")
cd "$dev"
test -f zeros3.go && test -f restore_identity_test.go && test -x "$guard"
echo 'ce61f6f9048012082fe0db480bc6780c1ca3b0edeb481841a12e3a48502fc4f3  zeros3.go' |sha256sum -c
test "$(go version | awk '{print $3}')" = go1.27.0
while IFS=$'\t' read -r id path sum;do
 case "$id" in
   MA596-PREGEN|MA603-PREGEN|MA606-PREGEN|MA607-PREGEN) git apply --no-index "$repo/${path%% above *}";;
   MA596-SELECTED|MA603-SELECTED|MA606-SELECTED|MA607-SELECTED)
      ZEROS3_PRODUCER_UPDATE=1 "$guard" -test.run '^TestDF45ProducerIdentity$' -test.count=1;;
   *) continue;;
 esac
 echo "$sum  zeros3.go"|sha256sum -c
 printf '%s\t%s\n' "$id" "$sum"
done <"$repo/reproduce/DF50_CHAIN.tsv"
echo '4f6eedd2894e25422020523b863e91024182d88e646538e6b590d76ccccb9131  zeros3.go'|sha256sum -c
env -u ZEROS3_PRODUCER_UPDATE go test -run '^TestDF45ProducerIdentity$' -count=1 zeros3.go restore_identity_test.go
