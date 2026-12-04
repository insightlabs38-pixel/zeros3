#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
pattern='^Test(MA14|ListParts_|ListMultipartUploads_|Multipart_|FB10PartPage(Goldens|ReplayAndReconciliation|MultipleLeaves)|FB10Multipart|FB02_MultipartChecksums|CopyObject(_|HTTP_)|Crash_CopyObject|RepCopyObjectAndMultipart|ListObjectsV2_)'
mkdir -p "$work"
git -C "$repo" worktree add -q --detach "$work/engine" "$pin"
cd "$work/engine"
cp "$here"/ma14{,_service}_test.go .
for side in base stack; do
  if [[ "$side" == stack ]]; then
    for p in "$here"/../patches/*.patch; do git apply --check "$p"; git apply "$p"; done
  fi
  {
    "$go" version
    sha256sum zeros3.go
    "$go" test -c -o "$work/suite.test" .
    "$work/suite.test" -test.v -test.timeout=5m -test.run "$pattern"
  } > "$work/$side.log" 2>&1
done
