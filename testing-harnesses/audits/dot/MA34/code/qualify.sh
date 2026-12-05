#!/usr/bin/env bash
# Args: pinned DF37 root, scratch MA34, MA33 audit dir, MA33 dev release dir, candidate modes.
set -euo pipefail
source_root=$(realpath "$1");work=$(realpath "$2");older=$(realpath "$3")
export MA33_FIXTURES=$(realpath "$4") GOMAXPROCS=2
shift 4
test "$(sha256sum "$source_root/zeros3.go"|cut -d ' ' -f1)" = 24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1
lab=$(mktemp -d)
trap 'rm -rf "$lab"' EXIT
cp "$source_root/go.mod" "$lab/"
for f in "$source_root/"*.go; do
  case "${f##*/}" in zeros3.go|lr[0-9]*_test.go|ma[0-9]*_test.go) continue;; esac
  cp "$f" "$lab/"
done
for p in testing-harnesses/{testdata/i1b-codecs,deep-frontier/DF0,testdata/b2-seek,z3/zstdz3/testdata}; do
  if test -e "$source_root/$p"; then mkdir -p "$lab/$(dirname "$p")"; cp -a "$source_root/$p" "$lab/$p"; fi
done
cp "$older/code/signed_test.go" "$lab/ma33_signed_test.go"
cd "$lab"
for v in stock "$@";do
   label=${v//+/-}
   cp "$work/variants/$v/zeros3.go" "$lab/zeros3.go"
   go test -c -o "$lab/$label.test"
   for f in nginx/archive lua/translate; do
     family=${f%/*}; lane=${f#*/}
     MA33_FAMILY=$family MA33_LANE=$lane "$lab/$label.test" -test.run '^TestMA33SignedArchive$' -test.v >"$work/raw/signed-$label-$family-$lane.log" 2>&1
   done
   if [[ "$v" != stock ]]; then
      "$lab/$label.test" -test.run '^(TestGF7TranslatedControl|TestGF7TranslatedAuthority|TestC11GzipProofCheckpoint|TestC2ArchiveFinishReopensAndRepeats)$' -test.v >"$work/raw/affected-$label.log" 2>&1
      go build -o "$lab/$label" zeros3.go >"$work/raw/standalone-$label.log" 2>&1
      printf '%s\n' 'Standalone Go build passed.' >>"$work/raw/standalone-$label.log"
   fi
done
