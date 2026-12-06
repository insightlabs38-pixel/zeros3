from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
if 'index' in mode:
 a='br = bufio.NewReaderSize(sec, 256<<10)'
 assert s.count(a)==1
 s=s.replace(a,'br = bufio.NewReaderSize(sec, int(min(uint64(256<<10), indexLen)))',1)
if 'cap' in mode:
 a=s.index('func verifyPackFileReport(')
 j=s.index('// previewPackPayload',a)
 t=s[a:j]
 t=t.replace('var decoded []byte','var decoded, owned []byte',1)
 old='buf, err := previewPackPayload(r, int(e.stored))'
 assert t.count(old)==1
 t=t.replace(old,'''var buf []byte
		var err error
		borrowed:=e.stored<=64<<10
		if borrowed {
			buf,err=previewPackPayload(r,int(e.stored))
		}else{
			if cap(owned)<int(e.stored){owned=make([]byte,maxPackedChunkBytes)}
			buf=owned[:e.stored]
			_,err=io.ReadFull(r,buf)
		}''')
 t=t.replace('_, _ = r.Discard(len(buf))','if borrowed { _,_ = r.Discard(len(buf)) }')
 s=s[:a]+t+s[j:]
Path(sys.argv[2]).write_text(s)
