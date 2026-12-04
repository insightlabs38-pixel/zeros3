#!/usr/bin/env bash
# Args: exact DF37 root, experiment working dir, chosen generated variant.
set -euo pipefail
source_root=$(realpath "$1")
work=$(realpath "$2")
variant=$3
export MA33_FIXTURES="$work/fixtures" GOMAXPROCS=2
source_sha=24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1
test "$(sha256sum "$source_root/zeros3.go"|cut -d ' ' -f1)" = "$source_sha"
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
cd "$lab"
cp "$work/code/signed_test.go" "$lab/ma33_signed_test.go"
for v in stock "$variant"; do
  label=selected; [[ "$v" != stock ]] || label=stock
  cp "$work/variants/$v/zeros3.go" "$lab/zeros3.go"
  go test -c -o "$lab/$label.test"
done
for i in 1 2; do
  if ((i%2)); then order=(stock selected); else order=(selected stock); fi
  for label in "${order[@]}"; do
    for lane in archive translate; do
      for family in lua nginx; do
        MA33_FAMILY=$family MA33_LANE=$lane "$lab/$label.test" -test.run '^TestMA33SignedArchive$' -test.v >"$work/raw/signed-$label-$family-$lane-$i.log" 2>&1
      done
    done
  done
done
cp "$work/variants/$variant/zeros3.go" "$lab/zeros3.go"
"$lab/selected.test" -test.run '^(TestGF7TranslatedControl|TestGF7TranslatedAuthority|TestC11GzipProofCheckpoint|TestC2ArchiveFinishReopensAndRepeats)$' -test.v >"$work/raw/affected.log" 2>&1
go build -o "$lab/zeros3" zeros3.go
printf 'Standalone Go build passed\n' >"$work/raw/standalone.log"
