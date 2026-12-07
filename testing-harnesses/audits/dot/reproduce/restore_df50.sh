#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
root="$PWD";d=$(dirname "$root")
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
go="$d/toolchain/go/bin/go"
export PATH="$d/toolchain/go/bin:$PATH"
exec 9>"$d/.small-native-compiler.lock";flock 9
cd chain50
"$go" test -c -o "$root/restore-producer.test" zeros3.go restore_identity_test.go
while IFS=$'\t' read -r id path sum;do
 case "$id" in
  DF50|DF49-AUDIT) continue;;
  MA478-PREGEN) :;;
  *-PREGEN)
   path=${path%% above *}
   for patch in ${path// then / };do git apply --no-index "$root/overlays/$patch";done;;
  MA478-SELECTED) "$d/toolchain/go/bin/gofmt" -w zeros3.go; ZEROS3_PRODUCER_UPDATE=1 "$root/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1 ;;
  *-SELECTED) ZEROS3_PRODUCER_UPDATE=1 "$root/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1 ;;
  *) exit 2;;
 esac
 echo "$sum  zeros3.go"|sha256sum -c
 printf '%s\t%s\n' "$id" "$sum"
done <"$root/overlays/reproduce/DF50_CHAIN.tsv"
"$go" test -run '^TestDF45ProducerIdentity$' -count=1 zeros3.go restore_identity_test.go
