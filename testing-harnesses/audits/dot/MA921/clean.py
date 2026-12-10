from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func carReadRange(');b=s.index('// encodeCAR',a);r=s[a:b]
for old,new in [('var pre, idx []byte','var pre, idx []byte\n bodyEnd:=int64(-1)'),
('pre = append(append(append(pre, carV2Pragma...), hdr[:]...), rep.padBefore...)','''pre = append(append(append(pre, carV2Pragma...), hdr[:]...), rep.padBefore...)
 if rep.hdrExact==nil {
  // This field came from the recipe's exact section lengths, not a stored exceptional header.
  bodyEnd=int64(len(pre))+int64(binary.LittleEndian.Uint64(hdr[24:]))
 }'''),
('var buf []byte\n\tfor i := range rep.refs {','''var buf []byte
 start:=0
 if off>=bodyEnd && bodyEnd>=pos { start=len(rep.refs);pos=bodyEnd }
 for i:=start;i<len(rep.refs);i++ {''')]:
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
