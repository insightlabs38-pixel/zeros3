#!/bin/bash
# Holdout H7: vet, race and fuzz on the pinned source (detached worktree at a43758fb). Results in $OUT.
set -u
SRC=${SRC:-/home/user/src49}
OUT=${OUT:-/home/user/w/holdout/h7}
mkdir -p "$OUT"; cd "$SRC"
echo "go: $(go version)  head: $(git rev-parse HEAD)  dirty: $(git status --short | wc -l)" > "$OUT/env.txt"
( go vet . > "$OUT/vet.txt" 2>&1; echo "rc=$?" >> "$OUT/vet.txt" )
( go test -race -count=1 -timeout 40m -run 'TestDF49|TestDF48|TestFB01R|TestFBJ2|TestDF38' . > "$OUT/race.txt" 2>&1; echo "rc=$?" >> "$OUT/race.txt" )
for f in FuzzFB01JournalScan FuzzFB01CheckpointReaders FuzzFB01RWatermarkSlot FuzzFB01RDesignBRecover FuzzDF38Registry FuzzDF38RootManifest FuzzDF40SealDesc FuzzDF22Sidecar; do
  ( go test -count=1 -run '^$' -fuzz "^$f\$" -fuzztime 60s . > "$OUT/fuzz-$f.txt" 2>&1; echo "rc=$?" >> "$OUT/fuzz-$f.txt" )
done
echo done > "$OUT/DONE"
