from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
text=(r/'recovery-df67/src/zeros3.go').read_text()
start=text.index('func (c *repReadCache) putRoot(')
end=text.index('\n}',start)+2
fn=text[start:end]
old='cost := 6*fileSize + 512'
assert fn.count(old)==1
helper='''var repRootChargeSizes = struct{ desc, ref int64 }{
 int64(reflect.TypeOf(repDesc{}).Size()),
 int64(reflect.TypeOf(repChunkRef{}).Size()),
}

// repCachedRootCharge accounts for the decoded descriptor's owned storage
// only in the measured large, single-descriptor shape. Retain the broader
// conservative wire heuristic for every other root.
func repCachedRootCharge(r *repRoot,fileSize int64)int64{
 if len(r.Descs)==1&&fileSize>=4096{
  for _,d:=range r.Descs{
   if len(d.Refs)>=128&&len(d.Refs)<=512&&len(d.offs)==len(d.Refs)+1{
    // Include root/map/queue overhead and a conservative allocator margin.
    n:=1024+int64(len(r.ManifestUUID))+repRootChargeSizes.desc+
       int64(cap(d.Refs))*repRootChargeSizes.ref+int64(cap(d.offs))*8
    return n+max(2048,n/4+256)
   }
  }
 }
 return 6*fileSize+512
}

'''
text=text[:start]+helper+fn.replace(old,'cost := repCachedRootCharge(r, fileSize)',1)+text[end:]
(p/'src/zeros3.go').write_text(text)
