from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1116/src/zeros3.go').read_text()
o='cost := 4*size + 256 // parsed members are several times their wire size'
assert s.count(o)==1
s=s.replace(o,'''cost:=repCachedObjectCharge(rep,size)''',1)
a=s.index('func (c *repReadCache) putRep(')
s=s[:a]+'''var repCacheObjectSizes=struct{object,member,index int64}{
 int64(reflect.TypeOf(repObject{}).Size()),
 int64(reflect.TypeOf(repMember{}).Size()),
 int64(reflect.TypeOf(repIndex{}).Size()),
}

// A large Parquet wrapper mostly holds an opaque recipe byte array.
// Charge its owned capacities explicitly. The existing conservative
// heuristic still governs other kinds and the small-object range.
func repCachedObjectCharge(rep *repObject,size int64)int64{
 if rep.Kind!=repKindParquet||len(rep.Recipe)<64<<10{return 4*size+256}
 t:=repCacheObjectSizes
 n:=t.object+int64(cap(rep.Recipe))+int64(cap(rep.Members))*t.member+int64(cap(rep.Indexes))*t.index
 for i:=range rep.Members{n+=int64(cap(rep.Members[i].Frame.Prefix))}
 return n+max(4096,n/8)
}

'''+s[a:]
(p/'src'/'zeros3.go').write_text(s)
