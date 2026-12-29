#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/xz-reference-recovery.XXXXXX");trap 'rm -rf "$w"' EXIT
case "$1" in
 chain)
  if ! test -f "$base/zs-bcj-fixtures3701/arm-0-0.raw" || ! test -f "$base/zs-bcj-fixtures3701/ppc64-0-0.raw";then
   python studies/3701/producer.py "$base" >"$w/3701.json";cmp studies/3700/out/result.json "$w/3701.json"
  fi
  if ! test -f "$base/zs-xz-chain3705/go-owner.raw" || ! test -f "$base/zs-xz-chain3705/ppc-object-29.filtered";then
   python studies/3705/producer.py "$base" >"$w/3705.json";cmp studies/3703/out/result.json "$w/3705.json"
  fi
  if ! test -f "$base/zs-xz-chain3706/case00.xz" || ! test -f "$base/zs-xz-chain3706/case29.xz";then
   python studies/3702/producer.py "$base" >"$w/3702.json";cmp studies/3702/out/producers.json "$w/3702.json"
   python studies/3706/producer.py "$base" >"$w/3706.json";cmp studies/3706/out/producers.json "$w/3706.json"
  fi
 ;;
 nar|concat)
  if ! test -f "$base/zs-nar3543/xz3559/holdout-4MiB-a.xz";then
   bash recovery-support/restore-nix-cache3550.sh
   python studies/3559/producer.py "$base" >"$w/3559.json";cmp studies/3559/out/result.json "$w/3559.json"
  fi
  if test "$1" = concat;then
   if ! test -f "$base/zs-nar3543/checked3576-none.xz";then python studies/3576/producer.py "$base" >"$w/3576.json";cmp studies/3576/out/producers.json "$w/3576.json";fi
   if ! test -f "$base/zs-nar3543/xz3612/mixed-pad-holdout.xz";then python studies/3612/reference.py "$base" >"$w/3612.json";cmp studies/3612/out/result.json "$w/3612.json";fi
  fi
 ;;
 x86)
  d="$base/zs-squashfs3511"
  if ! test -f "$d/bcj3524/control-33.xz" || ! test -f "$d/bcj3524/actual-0.xz";then
   bash recovery-support/restore-squashfs3511.sh
   if ! test -f "$d/xz-bcj-a.sqfs";then python studies/3518/producer.py "$base" >"$w/3518.json";cmp studies/3518/out/result.json "$w/3518.json";fi
   python studies/3524/producer.py "$base" >"$w/3524.json";cmp studies/3524/out/producer.json "$w/3524.json"
  fi
 ;;
 *) exit 2;;
esac
