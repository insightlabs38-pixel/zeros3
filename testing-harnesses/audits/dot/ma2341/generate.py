from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2338'/'generate.py'),str(p)],check=True)
s=p.read_text()
a=s.index('func buildRemoteReadIndex(');z=s.index('// parseRemoteReadIndex validates',a);q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('mode:=ma2338Direct.Load()\n','')
repl('cited := map[[32]byte]bool{}','''cited := map[[32]byte]bool{}
 mode:=ma2338Direct.Load()
 var headerCounts []uint16''')
assert q.count('for _, e := range entries {')==2
q=q.replace('for _, e := range entries {','for idx, e := range entries {')
repl('cited[[32]byte(bh[4:36])] = true','''cited[[32]byte(bh[4:36])] = true
 if mode==3{
  if headerCounts==nil{headerCounts=make([]uint16,len(entries))}
  headerCounts[idx]=binary.LittleEndian.Uint16(bh[2:4])
 }''')
a1=q.index('\t\tcase isBlockedCodec(e.codec):')
z1=q.index('   tableSize:=',a1)
q=q[:a1]+'''  case isBlockedCodec(e.codec):
   var n int
   reuse:=headerCounts!=nil && e.stored>=packBlockHeader
   if reuse {
    n=int(headerCounts[idx])
   }else{
    var bh [packBlockHeader]byte
    if _,err:=f.ReadAt(bh[:],int64(e.off));err!=nil{return nil,err}
    n=int(binary.LittleEndian.Uint16(bh[2:4]))
   }
'''+q[z1:]
line='if got,err:=f.ReadAt(tbl,int64(e.off));err!=nil{return nil,err}else if got!=len(tbl){return nil,io.ErrUnexpectedEOF}'
repl(line,line+'''
   if reuse && int(binary.LittleEndian.Uint16(tbl[2:4]))!=n {
    return nil,fmt.Errorf("remote: pack %s record %x changed its block count while building the read index",id,e.sha[:6])
   }''')
repl('if mode==1{','if mode==1||mode==3{')
repl('if mode!=1{data=append(data,rec...)}','if mode!=1&&mode!=3{data=append(data,rec...)}')
p.write_text(s[:a]+q+s[z:])
