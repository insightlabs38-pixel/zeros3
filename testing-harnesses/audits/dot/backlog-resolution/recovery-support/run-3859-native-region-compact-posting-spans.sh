#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3859/out/qualification.exit;then exit 0;fi
test "$(cat studies/3858/out/exit)" = 0;test "$(cat studies/3858/out/replay.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python - <<'PY'
import pathlib,json,hashlib
for r in json.load(open('studies/3858/out/corpus.json')):
 p=pathlib.Path(r['path']);b=p.read_bytes();assert len(b)==r['size'] and hashlib.sha256(b).hexdigest()==r['sha'],r['name']
PY
python studies/3859/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3859 '^TestActualRegion(CompactPostingSpans3859|LowFanout3859)$' producer_guard235_test.go owner_helpers1467_test.go studies/3859/out
