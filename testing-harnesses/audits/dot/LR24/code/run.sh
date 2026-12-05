#!/usr/bin/env bash
set -euo pipefail
: "${LR24_ROOT:?LR24_ROOT points to corpus, test binary and result output root}"
root=$LR24_ROOT
mkdir -p "$root/tmp" "$root/raw/matrix"
for corpus in bridge holdout; do
  for rep in 1 2 3; do
    case $rep in
      1) targets=(32 1 8 2);;
      2) targets=(2 32 1 8);;
      3) targets=(8 2 32 1);;
    esac
    cases=()
    for a in "${targets[@]}"; do cases+=("$a:4:mixed:forced" "$a:4:mixed:natural"); done
    cases+=(32:16:mixed:forced 2:4:clustered:forced 32:4:clustered:forced 32:16:clustered:forced)
    for cell in "${cases[@]}"; do
      IFS=: read -r target budget order seal <<< "$cell"
      label="${corpus}.${rep}.${target}.${budget}.${order}.${seal}"
      TMPDIR="$root/tmp" LR24_CORPUS="$root/fixtures/$corpus" LR24_BUDGET_MIB=$budget \
        LR24_ORDER=$order LR24_SEAL=$seal ZEROS3_SEGMENT_TARGET_MIB=$target \
        GOMAXPROCS=4 LR24_KEEP_EVERY=8 LR24_ALIGN=0 ZEROS3_SMALL_OBJECT_STORAGE=on ZEROS3_SEGMENT_MAX_KIB=1024 "$root/test" -test.run '^TestLR24SegmentRetention$' -test.v > "$root/raw/matrix/$label.log" 2>&1
    done
  done
done
