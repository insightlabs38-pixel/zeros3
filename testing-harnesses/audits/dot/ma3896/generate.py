from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x=s.index('func buildCARIndex(');y=s.index('out := binary.AppendUvarint(nil, codec)',x)
p=s[x:y]
old='''	rs := append([]carIndexRec(nil), recs...)
	sort.SliceStable(rs, func(i, j int) bool {'''
assert p.count(old)==1
p=p.replace(old,'''    return carSortAndEncodeIndex(codec,append([]carIndexRec(nil),recs...))
}

func carBuildOwnedIndex(codec uint64,recs []carIndexRec) []byte {
    if len(recs)<4096 {return buildCARIndex(codec,recs)}
    return carSortAndEncodeIndex(codec,recs)
}

func carSortAndEncodeIndex(codec uint64,rs []carIndexRec) []byte {
    if len(rs)>=4096 {
       slices.SortFunc(rs,func(a,b carIndexRec) int {
          if c:=cmp.Compare(a.mh,b.mh);c!=0{return c}
          if c:=cmp.Compare(len(a.digest),len(b.digest));c!=0{return c}
          if c:=bytes.Compare(a.digest,b.digest);c!=0{return c}
          return cmp.Compare(a.offset,b.offset)
       })
    } else {
	sort.SliceStable(rs, func(i, j int) bool {''')
p=p.rstrip()+'\n }\n '
s=s[:x]+p+s[y:]
assert s.count('buildCARIndex(codec, use)')==1 and s.count('buildCARIndex(rep.indexCodec, recs)')==1
s=s.replace('buildCARIndex(codec, use)','carBuildOwnedIndex(codec, use)').replace('buildCARIndex(rep.indexCodec, recs)','carBuildOwnedIndex(rep.indexCodec, recs)')
b.write_text(s)
