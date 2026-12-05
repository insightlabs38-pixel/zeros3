#!/usr/bin/env bash
set -euo pipefail
: "${LR24_ROOT:?LR24_ROOT points to corpus, test binary and result output root}"
root=$LR24_ROOT
mkdir -p "$root/tmp" "$root/raw/diagnostic"
for corpus in bridge holdout; do
  for rep in 1 2 3; do
    for t in 1 2 8 32; do
      for cadence in natural forced; do
        TMPDIR="$root/tmp" LR24_ALIGN=1 LR24_KEEP_EVERY=2 LR24_ORDER=mixed LR24_BUDGET_MIB=4 LR24_SEAL=$cadence \
           LR24_CORPUS="$root/fixtures/$corpus" ZEROS3_SEGMENT_TARGET_MIB=$t GOMAXPROCS=4 ZEROS3_SMALL_OBJECT_STORAGE=on ZEROS3_SEGMENT_MAX_KIB=1024 \
           "$root/test" -test.run '^TestLR24SegmentRetention$' -test.v > "$root/raw/diagnostic/$corpus.$rep.$t.4.half.$cadence.log" 2>&1
      done
    done
  done
  for t in 1 32; do
    for fs in ext4 tmpfs; do
      tmp="$root/tmp"
      if [[ "$fs" == tmpfs ]]; then tmp=/tmp; fi
      TMPDIR=$tmp LR24_ALIGN=1 LR24_KEEP_EVERY=8 LR24_ORDER=mixed LR24_BUDGET_MIB=4 LR24_SEAL=forced \
         LR24_CORPUS="$root/fixtures/$corpus" ZEROS3_SEGMENT_TARGET_MIB=$t GOMAXPROCS=4 ZEROS3_SMALL_OBJECT_STORAGE=on ZEROS3_SEGMENT_MAX_KIB=1024 \
         "$root/test" -test.run '^TestLR24SegmentRetention$' -test.v > "$root/raw/diagnostic/$corpus.1.$t.4.aligned.$fs.log" 2>&1
    done
  done
done
