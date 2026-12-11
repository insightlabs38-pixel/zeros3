from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1196/src/zeros3.go').read_text().replace('ma1196','ma1198')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('if mode==4{spare=', 'if mode==4||mode==5{spare=')
one('case 3,4:', 'case 3,4,5:')
one("if mode==3||mode==4{fmt.Printf","if mode==3||mode==4||mode==5{fmt.Printf")
one('r.disk.put(name,run[i].k.idx,run[i].data)', '''if prefetched&&admit!=nil&&ma1198Mode.Load()==5{
  r.disk.ma1198PutWithoutEviction(name,run[i].k.idx,run[i].data)
 }else{r.disk.put(name,run[i].k.idx,run[i].data)}''')
one('// drop clears page idx of name', '''// Test-only alternate put: speculative pages get idle room, not an
// eviction; keep the existing single slot write format and disk floor.
func(c *remoteDiskCache) ma1198PutWithoutEviction(name string,idx int64,data []byte){
 if !cacheSpare(c.dir,c.slot()){return}
 f,fh:=c.file(name,true)
 if f==nil{return}
 c.mu.Lock();defer c.mu.Unlock()
 if c.closed||c.files[name]!=f||f.f!=fh{return}
 if !f.slots[idx]&&c.used+2*c.slot()>c.limit{ma1198FullSkips.Add(1);return}
 buf:=make([]byte,len(data)+8)
 copy(buf,data)
 copy(buf[len(data):],remoteDiskMagic)
 binary.LittleEndian.PutUint32(buf[len(data)+4:],remoteDiskCRC(idx,data))
 if _,err:=fh.WriteAt(buf,idx*c.slot());err!=nil{return}
 c.stats.DiskWrites.Add(1)
 if !f.slots[idx]{f.slots[idx]=true;c.used+=c.slot()}
}

// drop clears page idx of name''')
(p/'src/zeros3.go').write_text(s)
