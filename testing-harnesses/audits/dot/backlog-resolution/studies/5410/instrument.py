from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b,n=1):
 global s
 assert s.count(a)==n,(a[:100],s.count(a),n)
 s=s.replace(a,b)
rep('failWrite  func() error // for tests\n}', 'failWrite  func() error // for tests\n fastSpillBuf []byte\n fastSpillTab []uint16\n fastSpillPages int64\n fastSpillSaved int64\n}')
rep('m.charge(-int64(len(m.free)*m.size + cap(m.scratch)))','m.charge(-int64(len(m.free)*m.size + cap(m.scratch) + cap(m.fastSpillBuf) + 2*cap(m.fastSpillTab)))\n m.fastSpillBuf=nil; m.fastSpillTab=nil')
rep('sum  uint32\n\tdisk bool\n}', 'sum  uint32\n stored int32 // physical stored bytes; 0 means not on disk\n}')
rep('out   bool // full pages go to disk\n}', 'out   bool // full pages go to disk\n compress bool // immutable sorted runs only\n}')
rep('if !p.disk {\n\t\tat, sum, err := r.m.write(p.b)','if p.stored == 0 {\n\t\tat, sum, stored, err := r.m.writeSpill5410(p.b,r.compress)')
rep('p.at, p.sum, p.disk = at, sum, true\n\t\tr.st.Spilled += int64(len(p.b))','p.at, p.sum, p.stored = at, sum, int32(stored)\n\t\tr.st.Spilled += int64(stored)')
rep('if p.disk {\n\t\tr.m.hole(p.at, int(p.n))\n\t}\n\tif p.b != nil || p.disk {','if p.stored != 0 {\n\t\tr.m.hole(p.at, int(p.stored))\n\t}\n\tif p.b != nil || p.stored != 0 {')
rep('if _, err := r.m.f.ReadAt(buf, p.at); err != nil {\n\t\treturn nil, fmt.Errorf("%w: %w", errBagDamaged, err)\n\t}', 'if err:=r.m.readSpill5410(p,buf);err!=nil{return nil,err}')
rep('r.m.read += int64(len(buf))\n\treturn buf, nil','r.m.read += int64(p.stored)\n\treturn buf, nil')
rep('if x.mark && p.disk && p.b == nil {','if x.mark && p.stored != 0 && p.b == nil {\n if p.stored!=p.n{return fmt.Errorf("%w: mutable compressed page",errBagDamaged)}')
rep('at, sum, err := m.write(*buf)','at, sum, stored, err := m.writeSpill5410(*buf,w.r.compress)')
rep('w.r.st.Spilled += int64(len(*buf))\n\tw.r.add(bagPage{at: at, sum: sum, n: int32(len(*buf)), rows: rows, disk: true})','w.r.st.Spilled += int64(stored)\n\tw.r.add(bagPage{at: at, sum: sum, n: int32(len(*buf)), rows: rows, stored:int32(stored)})')
rep('j.m.hole(q.at, int(q.n))','j.m.hole(q.at, int(q.stored))')
rep('l.disk = false','l.stored = 0')
rep('r := &bagRun{m: x.m, st: &x.st}','r := &bagRun{m: x.m, st: &x.st,compress:true}',2)
s+='''
// test-only compressed immutable sort spill reference. Raw write still owns
// allocation, quota, statfs, error injection and physical write accounting.
func(m *bagMem) writeSpill5410(b []byte,allow bool)(int64,uint32,int,error){
 if e:=m.ctx.Err();e!=nil{return 0,0,0,e}
 if allow&&len(m.fastSpillBuf)>0&&len(b)<=cap(m.fastSpillBuf)&&len(b)<=65536{
  rawBlocks:=(len(b)+bagBlock-1)/bagBlock
  if rawBlocks>=4{
   max:=min(cap(m.fastSpillBuf),(rawBlocks-1)*bagBlock)
   if z,ok:=spillFast5410(b,m.fastSpillBuf[:0:max],m.fastSpillTab);ok&&len(z)<len(b){
    compBlocks:=(len(z)+bagBlock-1)/bagBlock
    // Never grow the file instead of a valid raw-size existing hole.
    if compBlocks<rawBlocks&&(len(m.holes[int32(compBlocks)])>0||len(m.holes[int32(rawBlocks)])==0&&m.end+int64(compBlocks)*bagBlock<=m.most){
     at,_,e:=m.write(z);if e!=nil{return 0,0,0,e}
     m.fastSpillPages++;m.fastSpillSaved+=int64(rawBlocks-compBlocks)*bagBlock
     return at,crc32.Checksum(b,castagnoliTable),len(z),nil
    }
   }
  }
 }
 at,sum,e:=m.write(b);return at,sum,len(b),e
}
func(m *bagMem) readSpill5410(p *bagPage,b []byte)error{
 if p.stored<=0||p.stored>p.n||len(b)!=int(p.n){return errBagDamaged}
 if p.stored==p.n{if _,e:=m.f.ReadAt(b,p.at);e!=nil{return fmt.Errorf("%w: %w",errBagDamaged,e)};return nil}
 if int(p.stored)>cap(m.fastSpillBuf){return errBagDamaged}
 z:=m.fastSpillBuf[:int(p.stored)]
 if _,e:=m.f.ReadAt(z,p.at);e!=nil{return fmt.Errorf("%w: %w",errBagDamaged,e)}
 if _,e:=spillRead5410(z,b);e!=nil{return fmt.Errorf("%w: %w",errBagDamaged,e)}
 return nil
}
'''
p.write_text(s)
