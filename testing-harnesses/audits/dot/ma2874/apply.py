from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func ma2872OpenLocRun(');b=s.index('// spanN is span',a)
x=s[a:b].replace('func ma2872OpenLocRun(', 'func ma2874OpenLocRun(',1).replace('if arm&2==0{','if arm&6==0{',1)
i=x.index('\t\tbuf:=make([]byte,min(64<<10')
j=x.index('\n\t\tif check!=binary.',i)
x=x[:i]+'''		borrow:=arm&4!=0
		chunk:=min(64<<10,br.Size(),int(count)*2+nbk*4)
		var scratch []byte
		if !borrow{scratch=make([]byte,chunk)}
		check:=uint32(0)
		read:=0
		load:=func(n int)([]byte,error){
			var p []byte
			var e error
			if borrow{
				p,e=br.Peek(n)
				if e==io.EOF&&len(p)>0{e=io.ErrUnexpectedEOF}
			}else{
				var k int
				k,e=io.ReadFull(br,scratch[:n])
				p=scratch[:k]
			}
			if e==io.EOF&&read>0{e=io.ErrUnexpectedEOF}
			if e!=nil{return nil,e}
			read+=len(p)
			check=crc32.Update(check,castagnoliTable,p)
			return p,nil
		}
		drop:=func(n int){
			if borrow{_,e:=br.Discard(n);if e!=nil{panic("buffered run metadata accounting")}}
		}
		for k:=0;k<r.count;{
			n:=min(chunk/2,r.count-k)
			p,e:=load(2*n);if e!=nil{return fail(e)}
			for j:=range n{r.fps[k+j]=binary.LittleEndian.Uint16(p[j*2:])}
			drop(2*n)
			k+=n
		}
		for k:=1;k<=nbk;{
			n:=min(chunk/4,nbk-k+1)
			p,e:=load(4*n);if e!=nil{return fail(e)}
			for j:=range n{r.tbl[k+j]=binary.LittleEndian.Uint32(p[j*4:])}
			drop(4*n)
			k+=n
		}
'''+x[j:]
# Even the diagnostic uses an ordinary read error rather than a panic.
x=x.replace('drop:=func(n int){\n\t\t\tif borrow{_,e:=br.Discard(n);if e!=nil{panic("buffered run metadata accounting")}}\n\t\t}', 'drop:=func(n int)error{\n\t\t\tif borrow{_,e:=br.Discard(n);return e};return nil\n\t\t}')
x=x.replace('drop(2*n)','if e:=drop(2*n);e!=nil{return fail(e)}').replace('drop(4*n)','if e:=drop(4*n);e!=nil{return fail(e)}')
assert 'panic' not in x
Path(sys.argv[2]).write_text(s[:b]+x+s[b:])
