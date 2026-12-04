#!/usr/bin/env bash
set -euo pipefail
go=$1
shift
mkdir -p raw
python3 oracle.py
for tag in "$@";do
 case "$tag" in
 stock) flags=stock;;
 all) flags=hint,guardjoin,control,credit,length,snapshot;;
 sorted) flags=hint,sortjoin,control,credit,length,snapshot;;
 grown) flags=hint,guardjoin,control,credit,length,snapgrow;;
 direct) flags=snapdirect;;
 hint) flags=hint;;
 guard) flags=guardjoin;;
 hintmul) flags=hintmul;;
 esac
 mkdir -p "$tag"
 python3 variants.py base.go.txt "$tag/zeros3.go" "$flags"
 cp ma25_test.go ma25_oracle_test.go "$tag/"
 "$(dirname "$go")/gofmt" -w "$tag"/*.go
 (cd "$tag";GOMAXPROCS=4 "$go" test -c -o "../$tag.test" zeros3.go ma25_test.go ma25_oracle_test.go) >"raw/$tag.build.log" 2>&1
done
