from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func (rep *carRep) sectionLen')
b=s.index('// marshalParts',a)
f=s[a:b]
old='int64(len(binary.AppendUvarint(nil, uint64(cl+r.length))))'
assert f.count(old)==1
f=f.replace(old,'carUvarintWidth(uint64(cl+r.length))')
old='n := int64(len(binary.AppendUvarint(nil, uint64(len(rep.header))))) + int64(len(rep.header))'
assert f.count(old)==1
f=f.replace(old,'n := carUvarintWidth(uint64(len(rep.header))) + int64(len(rep.header))')
s=s[:a]+'''// carUvarintWidth counts the bytes of a base-128 unsigned varint, including zero.
func carUvarintWidth(n uint64) int64 {
 return int64((bits.Len64(n | 1) + 6) / 7)
}

'''+f+s[b:]
(p/'source/zeros3.go').write_text(s)
