from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func compileDeflateTranslation(');b=s.index('type detachedDeflateInput',a);r=s[a:b]
old='''	members := slices.Clone(parts)
	for _, m := range parts {
		idx.Sources = append(idx.Sources, m.SHA)
		idx.SourceSizes = append(idx.SourceSizes, int(m.Size))
	}'''
new='''modeGuard:=ma1026Guard.Load()
 var sourceEnds []int
 var sourceTotal int
 members:=slices.Clone(parts)
 for _,m:=range parts{
  idx.Sources=append(idx.Sources,m.SHA)
  idx.SourceSizes=append(idx.SourceSizes,int(m.Size))
  sourceTotal+=int(m.Size)
  if modeGuard>0{sourceEnds=append(sourceEnds,sourceTotal)}
 }'''
assert r.count(old)==1
r=r.replace(old,new)
old='''				load := func(off, n int) ([]byte, error) { return baseBits[off : off+n], nil }
				proved, err := translateReplayFrameMode(encoded, f, idx.SourceTables, load, encoding)'''
new='''
                var seen map[int]struct{}
                var footprint int64
                if modeGuard>0{seen=make(map[int]struct{})}
                load:=func(off,n int)([]byte,error){
                 if modeGuard>0{
                  lo,hi:=sort.SearchInts(sourceEnds,baseHeader+off+1),sort.SearchInts(sourceEnds,baseHeader+off+n)
                  for i:=lo;i<=hi;i++{if _,ok:=seen[i];!ok{
                   seen[i]=struct{}{}
                   footprint+=int64(idx.SourceSizes[i])
                  }}
                 }
                 return baseBits[off:off+n],nil
                }
                proved,err:=translateReplayFrameMode(encoded,f,idx.SourceTables,load,encoding)'''
assert r.count(old)==1
r=r.replace(old,new)
old='''				stats.PlannedBlocks++'''
new='''
                saved:=packPriceLen(raw)-packPriceLen(r)-int64(metaBytes)-32
                if modeGuard>0&&footprint>modeGuard*max(1,saved){
                 f.Raw=true
                 f.Header=repIRBlockMeta{}
                 encoded=raw
                }else{stats.PlannedBlocks++}'''
assert r.count(old)==1
s=s[:a]+r.replace(old,new)+s[b:]
anchor='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
assert s.count(anchor)==1
s=s.replace(anchor,'''func (f *packFile) ReadAt(p []byte,off int64)(int,error){
 if f.body==nil{
  n,e:=f.File.ReadAt(p,off)
  ma1026PackCalls.Add(1)
  ma1026PackBytes.Add(int64(n))
  return n,e
 }
''')
(p/'src'/'zeros3.go').write_text(s)
