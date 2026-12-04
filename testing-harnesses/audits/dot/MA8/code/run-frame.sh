#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw" "$scratch/bin"
for v in base frame; do
 w="$scratch/frame-$v"
 git -C "$repo" worktree add --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $v == frame ]]; then git apply --check "$here/../patches/frame.patch"; git apply "$here/../patches/frame.patch"; fi
  cp "$here/ma8_frame_test.go" .
  "$go" test -c -o "$scratch/bin/ma8-$v.test"
  "$scratch/bin/ma8-$v.test" -test.v -test.run '^(TestMA8FrameByteReceipt|TestJournal_FrameEncodeDecodeRoundTrip|TestJournal_MultiFrameReplay|TestFB01CleanJournalReopensUnchanged|TestFB01RWatermarkLifecycle|TestFB01RWatermarkWriteFailure|TestP1B_GroupCommit_JournalFailureFailsWholeBatch|TestFBJ2JournalMicro)$' > "$scratch/raw/frame-qual-$v.log"
 )
done
cmp <(grep 'exact journal' "$scratch/raw/frame-qual-base.log") <(grep 'exact journal' "$scratch/raw/frame-qual-frame.log")
bash "$here/ab.sh" "$scratch/bin" "$scratch/raw" frame
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
