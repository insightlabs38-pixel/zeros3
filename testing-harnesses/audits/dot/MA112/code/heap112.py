from pathlib import Path
import re,sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
def only(old,new):
 global s
 if s.count(old)!=1:raise ValueError((mode,s.count(old),old[:75]))
 s=s.replace(old,new)
if mode in ('count','all'):
 a=s.index('func repCLlimitedHeapEntries');z=s.index('\n// Port source:',a)
 h=s[a:z]
 h=h.replace('func repCLlimitedHeapEntries(h []byte) (es []repCLBlobEntry, err error) {','''func repCLlimitedHeapEntries(h []byte) ([]repCLBlobEntry,error) {
 n,e:=repCLscanHeapEntries(h,nil)
 if e!=nil||n==0{return nil,e}
 es:=make([]repCLBlobEntry,n)
 if _,e=repCLscanHeapEntries(h,es);e!=nil{return nil,e}
 return es,nil
}

func repCLscanHeapEntries(h []byte,es []repCLBlobEntry)(count int,e error) {''')
 h=h.replace('return nil, repCL','return 0, repCL')
 h=h.replace('if len(es) >= 1<<18 {','if count >= 1<<18 {')
 h=h.replace('es = append(es, repCLBlobEntry{uint32(p), uint32(p + w), uint32(n)})','''if es!=nil {
  if count>=len(es){return 0,repCLunsup("heap does not end on an entry boundary")}
  es[count]=repCLBlobEntry{uint32(p),uint32(p+w),uint32(n)}
 }
 count++''').replace('return es, nil','return count, nil')
 s=s[:a]+h+s[z:]
if mode in ('slab','all'):
 only('''	for t := 0; t < repCLNumTables; t++ {
		n := int(f.Tables[t].Rows)
		c.IDs[t] = make([]repIXIdentity, n)
		c.state[t] = make([]uint8, n)
	}''',''' ids:=make([]repIXIdentity,int(rows))
 states:=make([]uint8,int(rows))
 off:=0
 for t:=0;t<repCLNumTables;t++{
  end:=off+int(f.Tables[t].Rows)
  c.IDs[t]=ids[off:end:end]
  c.state[t]=states[off:end:end]
  off=end
 }''')
if mode in ('page','rank','all'):
 a=s.index('\thv.BlobAt = make(');z=s.index('\n\tc.HV,',a)
 h=s[a:z]
 assert 'hv.USAt[e.Off]' in h
 s=s[:a]+''' hv.BlobAt=repCLMakeHeapIndex(hv.Blobs)
 hv.USAt=repCLMakeHeapIndex(hv.USes)'''+s[z:]
 only('BlobAt, USAt map[uint32]int','BlobAt, USAt repCLHeapIndex')
 only('blobAt              map[uint32]int','blobAt              repCLHeapIndex')
 only('usAt                map[uint32]int','usAt                repCLHeapIndex')
 only('h.USAt[v&0xffffff]','h.USAt.get(v&0xffffff)')
 assert s.count('h.BlobAt[off]')==2 and s.count('c.blobAt[off]')==2
 s=s.replace('h.BlobAt[off]','h.BlobAt.get(off)').replace('c.blobAt[off]','c.blobAt.get(off)')
 key='// Port source: zeros3-z3/clrz3/heap.go\n// HeapView is the entry structure'
 assert s.count(key)==1
 build='''
 last:=int(es[len(es)-1].Off>>10)
 if len(es)>=32 && last+2<=2*len(es){
  x.pages=make([]uint32,last+2)
  for _,e:=range es{x.pages[(e.Off>>10)+1]++}
  for j:=1;j<len(x.pages);j++{x.pages[j]+=x.pages[j-1]}
 }
'''
 if mode in ('rank','all'):
  build='''
 last:=int(es[len(es)-1].Off>>6)
 if len(es)>=32 && last+1<=2*len(es){
  x.bitmap=make([]uint64,last+1)
  x.rank=make([]uint32,last+1)
  for _,e:=range es{x.bitmap[e.Off>>6]|=uint64(1)<<(e.Off&63)}
  var r uint32
  for i,w:=range x.bitmap{x.rank[i]=r;r+=uint32(bits.OnesCount64(w))}
 }
'''
 helper='''// repCLHeapIndex borrows the checked, immutable heap entry inventory.
type repCLHeapIndex struct{
 es []repCLBlobEntry
 pages []uint32
 bitmap []uint64
 rank []uint32
 legacy map[uint32]int
}
func repCLMakeHeapIndex(es []repCLBlobEntry) (x repCLHeapIndex){
 x.es=es
 if len(es)==0{return x}
 for i:=1;i<len(es);i++{
  if es[i-1].Off>=es[i].Off{
   x.legacy=make(map[uint32]int,len(es))
   for j,e:=range es{x.legacy[e.Off]=j}
   return x
  }
 }
'''+build+''' return x
}
func (x *repCLHeapIndex) get(q uint32)(int,bool){
 if x.legacy!=nil{i,ok:=x.legacy[q];return i,ok}
 if len(x.bitmap)!=0{
  i:=int(q>>6); m:=uint64(1)<<(q&63)
  if i>=len(x.bitmap)||x.bitmap[i]&m==0{return 0,false}
  return int(x.rank[i])+bits.OnesCount64(x.bitmap[i]&(m-1)),true
 }
 lo,hi:=0,len(x.es)
 if len(x.pages)!=0{
  j:=int(q>>10)
  if j>=len(x.pages)-1{return 0,false}
  lo,hi=int(x.pages[j]),int(x.pages[j+1])
 }
 i:=lo+sort.Search(hi-lo,func(i int)bool{return x.es[lo+i].Off>=q})
 if i==hi||x.es[i].Off!=q{return 0,false}
 return i,true
}

'''
 s=s.replace(key,helper+key)
Path(dst).write_text(s)
