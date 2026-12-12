from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('func buildRemoteReadIndex(');z=s.index('// parseRemoteReadIndex validates',a)
q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('func buildRemoteReadIndex(', 'var ma2338Direct atomic.Uint32\n\nfunc buildRemoteReadIndex(')
repl('\tcount := 0\n','\tcount := 0\n mode:=ma2338Direct.Load()\n')
a1=q.index('\t\t\ttbl := make([]byte, packBlockHeader+n*packBlockEntry)')
z1=q.index('\t\t\tkind = remoteReadTable',a1)
q=q[:a1]+'''   tableSize:=packBlockHeader+n*packBlockEntry
   if tableSize>int(e.stored){
    return nil,fmt.Errorf("remote: pack %s record %x has a truncated block table",id,e.sha[:6])
   }
   var tbl []byte
   if mode==1||mode==3{
    data=slices.Grow(data,tableSize)
    data=data[:start+tableSize]
    tbl=data[start:]
   }else{
    tbl=make([]byte,tableSize)
   }
   if got,err:=f.ReadAt(tbl,int64(e.off));err!=nil{return nil,err}else if got!=len(tbl){return nil,io.ErrUnexpectedEOF}
   if _,err:=parsePackBlocksCodec(e.codec,tbl,int(e.stored),e.logical);err!=nil{
    return nil,fmt.Errorf("remote: pack %s record %x: %w",id,e.sha[:6],err)
   }
   if mode!=1&&mode!=3{data=append(data,tbl...)}
'''+q[z1:]
repl('''			rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)''','''   var rec []byte
   if mode==1{
    data=slices.Grow(data,int(e.stored))
    data=data[:start+int(e.stored)]
    rec=data[start:]
   }else{
    rec=make([]byte,e.stored)
   }
   if got,err:=f.ReadAt(rec,int64(e.off));err!=nil{return nil,err}else if got!=len(rec){return nil,io.ErrUnexpectedEOF}
   if mode!=1{data=append(data,rec...)}''')
p.write_text(s[:a]+q+s[z:])
