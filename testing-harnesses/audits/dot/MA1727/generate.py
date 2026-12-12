from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'lr564/generate.py',str(p)],check=True)
s=p.read_text()
o='func (st *packState) readPackedSpan('
assert s.count(o)==1
s=s.replace(o,'var ma1727HeaderLog int\n\n'+o)
a=s.index('\thead := make([]byte, rh+packBlockHeader');b=s.index('\tif !packRecordHeaderOK(head, e)',a)
q=s[a:b];assert 'rd.ReadAt' in q
s=s[:a]+'''	start := int64(loc.off)-int64(rh)
	upper:=min(rh+int(loc.stored),rh+packBlockHeader+packBlockEntry*((int(loc.logical)>>packBlockMinLog)+1))
	want:=upper
	if ma1727HeaderLog!=0 && w==nil{
		want=min(want,rh+packBlockHeader+packBlockEntry*((int(loc.logical)+(1<<ma1727HeaderLog)-1)>>ma1727HeaderLog))
	}
	head:=make([]byte,want)
	if _,err:=rd.ReadAt(head,start);err!=nil{return nil,0,fmt.Errorf("pack: reading chunk %x: %w",sum,err)}
	if want<upper && want>=rh+packBlockHeader{
		n:=int(binary.LittleEndian.Uint16(head[rh+2:rh+4]))
		end:=min(upper,rh+packBlockHeader+packBlockEntry*n)
		if end>want{
			head=append(head,make([]byte,end-want)...)
			if _,err:=rd.ReadAt(head[want:],start+int64(want));err!=nil{return nil,0,fmt.Errorf("pack: reading chunk %x: %w",sum,err)}
		}
	}
'''+s[b:]
p.write_text(s)
