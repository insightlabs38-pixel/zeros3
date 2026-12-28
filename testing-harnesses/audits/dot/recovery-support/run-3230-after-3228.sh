#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3228/out/qualification.exit)" = 0
test "$(cat studies/3225/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-ipcfile3230.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";for n in 2553 2555 2594 2600 3225;do patch --fuzz=0 -p1 < "/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/3225/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys
p=pathlib.Path('studies/3230');s=pathlib.Path(sys.argv[1]).read_text().splitlines();a=['']+p.joinpath('syntax.go.txt').read_text().splitlines()[1:];assert any('func (s *Store) FileTreeComposeArrowIPCStreams' in x for x in s)
p.joinpath('native.patch').write_text('--- a/zeros3.go\n+++ b/zeros3.go\n@@ -%d,3 +%d,%d @@\n'%(len(s)-2,len(s)-2,len(a)+3)+''.join(' '+x+'\n' for x in s[-3:])+''.join('+'+x+'\n' for x in a))
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3230 '^TestBacklogNativeArrowIPC(Compose3225|FileStream3230)$' producer_guard235_test.go owner_helpers1467_test.go studies/3230/out
