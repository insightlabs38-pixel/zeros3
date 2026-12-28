#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3234/out/qualification.exit)" = 0
test "$(cat studies/3230/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-ipccoalesce3248.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";for n in 2553 2555 2594 2600 3225 3230;do patch --fuzz=0 -p1 < "/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/3230/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys,difflib
p=pathlib.Path('studies/3248');s=pathlib.Path(sys.argv[1]).read_text();a=s.index('func (s *Store) FileTreeConvertArrowIPCFileToStream');b=s.index('ranges = append(ranges, ComposeRange{Data:',a)
old=s[a:b];needle='for _, span := range p.spans {\n\t\tn := span.n\n\t\tranges = append(ranges, ComposeRange{Source: &k, Offset: span.off, Length: &n})\n\t}'
assert old.count(needle)==1
old=old.replace(needle,'''for _,span:=range p.spans{
 if len(ranges)>0&&ranges[len(ranges)-1].Offset+*ranges[len(ranges)-1].Length==span.off{*ranges[len(ranges)-1].Length+=span.n;continue}
 n:=span.n;ranges=append(ranges,ComposeRange{Source:&k,Offset:span.off,Length:&n})
 }''')
new=s[:a]+old+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3248 '^TestBacklogNativeArrowIPC(Compose3225|FileStream3248)$' producer_guard235_test.go owner_helpers1467_test.go studies/3248/out
