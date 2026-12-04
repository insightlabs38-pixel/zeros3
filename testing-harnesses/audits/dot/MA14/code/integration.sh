#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
gofmt=$("$go" env GOROOT)/bin/gofmt
pattern='^Test(MA14|ListParts_|ListMultipartUploads_|Multipart_|FB10PartPage(Goldens|ReplayAndReconciliation|MultipleLeaves)|FB10Multipart|FB02_MultipartChecksums|CopyObject(_|HTTP_)|Crash_CopyObject|RepCopyObjectAndMultipart|ListObjectsV2_)'
mkdir -p "$work"
git -C "$repo" worktree add -q --detach "$work/engine" "$pin"
cd "$work/engine"
cp "$here"/ma14{,_service,_flat}_test.go .
for side in base stack; do
  if [[ "$side" == stack ]]; then
    for p in "$here"/../patches/*.patch; do
      [[ "$p" != */partxml.patch ]] || continue # Tested separately; not selected.
      if [[ "$p" == */uploadfilter.patch && ${MA14_PICK_FLAT:-0} == 1 ]]; then
        p="$here/../alternatives/flat.patch"
      fi
      git apply --check "$p"; git apply "$p"
    done
    test -z "$("$gofmt" -l zeros3.go)"
  fi
  {
    "$go" version
    sha256sum zeros3.go
    "$go" test -c -o "$work/suite.test" .
    "$work/suite.test" -test.v -test.timeout=5m -test.run "$pattern"
  } > "$work/$side.log" 2>&1
done
# Focus race instrumentation on immutable capture and part replacement.
"$go" test -race -count=2 -timeout=4m -v -run '^Test(MA14(Parts|FlatPair)|Multipart_Concurrency_(DifferentPartNumbersAllSurvive|CompleteRacingUploadPartIsRaceFree)|FB10PartPageMultipleLeaves)$' . > "$work/race.log" 2>&1
