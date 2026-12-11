from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func journalBlockHashesN(')
b=s.index('// journalLastCRC',a)
f=s[a:b]
f=f.replace('func journalBlockHashesN(','''var ma1583Fast bool
func journalBlockHashesN(f io.ReaderAt, to, block int64, prior [][32]byte, priorTo int64) ([][32]byte, error){
	if ma1583Fast{return ma1583Lean(f,to,block,prior,priorTo)}
	return ma1583Original(f,to,block,prior,priorTo)
}

func ma1583Original(''',1)
g=f[f.index('func ma1583Original('):]
g=g.replace('func ma1583Original(', 'func ma1583Lean(',1)
x='\ttodo := make(chan int, len(out))'
assert g.count(x)==1
g=g.replace(x,'''	if reuse==len(out){return out,nil}
	if len(out)-reuse==1 {
		off:=int64(reuse)*block
		size:=to-off
		h:=sha256.New()
		if tail!=nil && off<=tailAt && tailAt<=off+size {
			if err:=h.(encoding.BinaryUnmarshaler).UnmarshalBinary(tail);err!=nil{return out,err}
			size-=tailAt-off
			off=tailAt
		}
		if size!=0 {
			buf:=make([]byte,min(1<<20,size))
			n,err:=io.CopyBuffer(h,io.NewSectionReader(f,off,size),buf)
			if err!=nil||n!=size{return out,cmp.Or(err,io.ErrUnexpectedEOF)}
		}
		h.Sum(out[reuse][:0])
		return out,nil
	}
	todo := make(chan int, len(out)-reuse)''')
p.write_text(s[:a]+f+g+s[b:])
