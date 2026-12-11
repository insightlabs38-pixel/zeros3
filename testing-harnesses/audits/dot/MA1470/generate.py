from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr505/src/zeros3.go').read_text().replace('lr505','ma1470')
a=s.index('func packDictCopy(');b=s.index('\n// fileDictFunc',a)
part=s[a:b]
x='entries,_,err:=readPackLayout(index,size)'
assert part.count(x)==1
part=part.replace(x,'''var entries []packEntry
 if ma1470ReuseScan {
     w:=ma1470TakeScratch()
     defer ma1470PutScratch(w)
     entries,err=w.read(index,size)
 }else{
     entries,_,err=readPackLayout(index,size)
 }''')
s=s[:a]+part+s[b:]
s=s[:a]+'''
var ma1470ReuseScan bool
const ma1470ScratchRows = 4096
type ma1470DictionaryScan struct {
    rows []packEntry
    digest packDigestSet
    br *bufio.Reader
    nextBuf int
}
var ma1470Spare = make(chan *ma1470DictionaryScan,2)
func ma1470TakeScratch()*ma1470DictionaryScan{
    select{case w:=<-ma1470Spare:return w;default:return new(ma1470DictionaryScan)}
}
func ma1470PutScratch(w *ma1470DictionaryScan){
    if w.br!=nil{w.br.Reset(nil)}
    select{case ma1470Spare<-w:default:}
}
func(w *ma1470DictionaryScan)read(f io.ReaderAt,size int64)([]packEntry,error){
    if w.nextBuf>0&&(w.br==nil||w.br.Size()<w.nextBuf){w.br=bufio.NewReaderSize(nil,w.nextBuf)}
    var es []packEntry
    seen:=&w.digest
    _,err:=scanPackLayout(f,size,w.br,func(n uint64){
      if n>ma1470ScratchRows {
        es=make([]packEntry,0,n)
        seen=new(packDigestSet)
      }else{
        if n>=128{w.nextBuf=max(w.nextBuf,scanBufSize(int64(n)*packIndexEntrySize,256<<10))}
        es=slices.Grow(w.rows[:0],int(n))[:0]
      }
      seen.reset(n)
    },func(_ uint64,e *packEntry)error{
      seen.add(&e.sha)
      es=append(es,*e)
      return nil
    })
    if err==nil {err=seen.check(len(es),func(i int)*[32]byte{return &es[i].sha})}
    if cap(es)<=ma1470ScratchRows{w.rows=es}
    if err!=nil{return nil,err}
    return es,nil
}

'''+s[a:]
(p/'src/zeros3.go').write_text(s)
t=(p/'lr505-pristine.go').read_text().replace('LR505','MA1470').replace('lr505','ma1470').replace('IndependentCacheTemperatures','DictionaryScanAllocation')
t=t.replace('"net/http/httptest"','"net/http/httptest"\n "runtime"')
t=t.replace('for mode:=0;mode<4;mode++{','''for pair:=0;pair<5;pair++{
      for j:=0;j<2;j++{
       arm:=(pair+j)%2
       ma1470ReuseScan=arm==1
       const mode=0''')
t=t.replace('start:=time.Now()','var pre,post runtime.MemStats\n runtime.ReadMemStats(&pre);start:=time.Now()')
t=t.replace('elapsed:=time.Since(start)','elapsed:=time.Since(start);runtime.ReadMemStats(&post)')
t=t.replace('mode n=%d arm=%d requests=', 'pair=%d n=%d arm=%d requests=').replace('dict_bytes=%d ns=%d','dict_bytes=%d ns=%d alloc=%d allocations=%d')
t=t.replace('n,mode,count,manifests','pair,n,arm,count,manifests')
t=t.replace('bytesRead[1],elapsed.Nanoseconds())','bytesRead[1],elapsed.Nanoseconds(),post.TotalAlloc-pre.TotalAlloc,post.Mallocs-pre.Mallocs)')
t=t.replace('  purgeDict()\n }','  }\n  purgeDict()\n }')
(p/'src/ma1470_test.go').write_text(t)
