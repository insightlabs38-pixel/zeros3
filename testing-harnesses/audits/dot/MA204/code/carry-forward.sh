#!/usr/bin/env bash
# A safe local composition only. None of these operations change a branch.
set -euo pipefail
closed=${1:?source extracted from closed DF45}
frozen=${2:?source extracted from frozen DF44}
audit=${3:?MA203 overlay restored using RECENT_DF44.md}
patch=${4:?producer-table.patch path}
out=${5:?new disposable output folder}
mkdir -p "$out"
closed=$(realpath "$closed"); frozen=$(realpath "$frozen")
audit=$(realpath "$audit"); patch=$(realpath "$patch")
cd "$out"
git merge-file -p -L DF45 -L DF44 -L audit-MA203 "$closed" "$frozen" "$audit" >zeros3.go
echo "9188ee2cf7dd0e21bdfd241368cd8d8a2a3867d09797e8d1ba24100b974282b7  zeros3.go" | sha256sum -c -
sha256sum zeros3.go
patch --fuzz=0 -s zeros3.go < "$patch"
echo "2c2b04ccdf991cffcb339bec88a7bfa23f63e5f3b72eb8375c5ae932300b1a76  zeros3.go" | sha256sum -c -
sha256sum zeros3.go
# For real validation use DF45 root test files in a disposable module:
# go test -count=1 -run '^TestDF45ProducerIdentity$' -v .
