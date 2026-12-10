from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func buildCARIndex(')
b=s.index('\nconst (',a)
f=s[a:b]
copy=f.replace('func buildCARIndex(', 'func ma906OwnedIndex(',1)
copy=copy.replace('rs := append([]carIndexRec(nil), recs...)\n\tsort.SliceStable(rs, func(i, j int) bool {\n\t\ta, b := rs[i], rs[j]', 'rs := recs\n slices.SortFunc(rs, func(a,b carIndexRec) int {')
for old,new in [('return a.mh < b.mh','return cmp.Compare(a.mh,b.mh)'),('return len(a.digest) < len(b.digest)','return cmp.Compare(len(a.digest),len(b.digest))'),('return c < 0','return c'),('return a.offset < b.offset','return cmp.Compare(a.offset,b.offset)')]:
 assert copy.count(old)==1
 copy=copy.replace(old,new)
copy=copy.replace('out := binary.AppendUvarint(nil, codec)', '''size := 4 + len(binary.AppendUvarint(nil,codec))
 for i,r:=range rs {
  group:= i==0 || rs[i-1].mh!=r.mh
  if codec!=carIdxSorted && group {size+=8+4}
  if group || len(rs[i-1].digest)!=len(r.digest) {size+=4+8}
  size+=len(r.digest)+8
 }
 out := binary.AppendUvarint(make([]byte,0,size), codec)''')
s=s[:b]+copy+s[b:]
if '\n\t"cmp"\n' not in s:
 i=s.index('\nimport (')
 s=s[:i]+s[i:].replace('import (','import (\n "cmp"',1)
a=s.index('func (rep *carRep) buildDerivedIndex(')
b=s.index('// marshalParts',a)
f=s[a:b]
needle='c, _, _ := parseCARCID(rep.cidOf(r))'
assert f.count(needle)==1
f=f.replace(needle,'''var c carCID
 if ma906Mode.Load() & 2 != 0 && r.derived && ma906CanonicalSHA256(rep.prefixes[r.prefix]) {
 c.HashCode,c.Digest=carMhSHA2_256,r.sum[:]
 }else{
 c, _, _ = parseCARCID(rep.cidOf(r))
 }''')
f=f.replace('return buildCARIndex(rep.indexCodec, recs)','if ma906Mode.Load() & 1 != 0 {return ma906OwnedIndex(rep.indexCodec,recs)}\n return buildCARIndex(rep.indexCodec, recs)')
s=s[:a]+f+'''func ma906CanonicalSHA256(p []byte) bool {
 return len(p)==2 && p[0]==0x12 && p[1]==0x20 ||
   len(p)==4 && p[0]==1 && (p[1]==0x55 || p[1]==0x70) && p[2]==0x12 && p[3]==0x20
}
\n'''+s[b:]
(p/'src/zeros3.go').write_text(s)
