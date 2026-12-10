from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma972/src/zeros3.go').read_text().replace('ma972','ma979')
a='if call.Rep.Kind == repKindSQLite {'
# Narrow to the one reader scope; there can be unrelated dispatches elsewhere.
ix=s.index('func (s *Store) repOpenEnvReader(')
j=s.index('// openObjectReader',ix)
r=s[ix:j]
assert r.count(a)==1
r=r.replace(a,'if ma979Mode.Load()!=0&&call.Rep.Kind==repKindSQLite {').replace('0 < length && length < int64(repStreamPiece)','0<length&&length<=16<<10').replace('ma979Mode.Load() && chunkCap <= 64<<10+1','ma979Mode.Load()==2&&chunkCap<=(16<<10)+1')
assert 'ma979Mode.Load()==2' in r
(p/'src'/'zeros3.go').write_text(s[:ix]+r+s[j:])
