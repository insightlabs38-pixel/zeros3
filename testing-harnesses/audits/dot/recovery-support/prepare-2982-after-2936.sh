#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2936/out/qualification.exit)" = 0
src=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$src/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
dir=$(mktemp -d "$TMPDIR/zs-tile-zlib.XXXXXX");trap 'rm -rf "$dir"' EXIT
cp "$src/zeros3.go" "$dir/zeros3.go"
(cd "$dir";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2982/feature-hooks.patch)
python - "$dir/zeros3.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
core=pathlib.Path('studies/2982/zlib.go.txt').read_text()
# Hold optimizer admission until a truthful read-model successor is qualified.
key='if kind == repKindGzip || kind == repKindZstd {'
start=s.index('func (m *authMigrator) planRepGroups()')
at=s.index(key,start)
s=s[:at]+'if kind == repAnalyzeTileZlib { continue }\n\t\t'+s[at:]
# Reader kind label is descriptive, not an admission rule.
s=s.replace('repKindSource: "source"}','repKindSource: "source", repKindTileZlib:"tile-zlib"}',1)
p.write_text(s+'\n'+core)
PY
gofmt -w "$dir/zeros3.go"
diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go "$dir/zeros3.go" >studies/2982/native.patch || test "$?" = 1
