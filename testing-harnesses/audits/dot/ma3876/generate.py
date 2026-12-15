from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x=s.index('func buildCARIndex(');y=s.index('out := binary.AppendUvarint(nil, codec)',x)
p=s[x:y]
assert p.count('rs := append([]carIndexRec(nil), recs...)')==1
p=p.replace('''	rs := append([]carIndexRec(nil), recs...)
	sort.SliceStable(rs, func(i, j int) bool {''','''    return ma3876BuildCARIndex(codec,append([]carIndexRec(nil),recs...))
}

func ma3876BuildCARIndex(codec uint64, rs []carIndexRec) []byte {
    if ma3876Mode&1!=0 {
      slices.SortFunc(rs,func(a,b carIndexRec)int {
        if c:=cmp.Compare(a.mh,b.mh);c!=0{return c}
        if c:=cmp.Compare(len(a.digest),len(b.digest));c!=0{return c}
        if c:=bytes.Compare(a.digest,b.digest);c!=0{return c}
        return cmp.Compare(a.offset,b.offset)
      })
    } else {
	sort.SliceStable(rs, func(i, j int) bool {''')
assert p.count('})')==2
p=p.rstrip()+'\n }\n '
s=s[:x]+p+s[y:]
p='''func ma3876MaybeOwned(codec uint64,recs []carIndexRec) []byte {
    if ma3876Mode&2!=0 {return ma3876BuildCARIndex(codec,recs)}
    return buildCARIndex(codec,recs)
}

'''
x=s.index('func buildCARIndex(')
s=s[:x]+p+s[x:]
assert s.count('buildCARIndex(codec, use)')==1 and s.count('buildCARIndex(rep.indexCodec, recs)')==1
s=s.replace('buildCARIndex(codec, use)','ma3876MaybeOwned(codec, use)').replace('buildCARIndex(rep.indexCodec, recs)','ma3876MaybeOwned(rep.indexCodec, recs)')
b.write_text(s)
