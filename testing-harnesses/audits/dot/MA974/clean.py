from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'ma879/pristine/zeros3.go').read_text()
candidate=(p.parent/'ma971/src/zeros3.go').read_text()
a='type repChanWriter struct {'
b='// openObjectReader is the one read-path selection:'
section=candidate[candidate.index(a):candidate.index(b)]
old='ma971Mode.Load() && call.Rep.Kind == repKindSQLite'
assert section.count(old)==1
section=section.replace(old,'call.Rep.Kind == repKindSQLite')
old='0 < length && length < int64(repStreamPiece)'
assert section.count(old)==1
section=section.replace(old,'0 < length && length <= 16<<10')
(p/'source'/'zeros3.go').write_text(base[:base.index(a)]+section+base[base.index(b):])
