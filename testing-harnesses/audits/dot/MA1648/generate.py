from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func readTxnUnits(')
b=s.index('\n// ====',a)
q=s[a:b]
q='''// Experiment: collect real file reads in only the transaction-unit reader.
var ma1648Experiment int
var ma1648Ops,ma1648Bytes atomic.Int64

type ma1648Window struct {
	first int64
	data []byte
}

func ma1648Read(f *os.File,p []byte,off int64)(int,error){
	n,err:=f.ReadAt(p,off)
	ma1648Ops.Add(1)
	ma1648Bytes.Add(int64(n))
	return n,err
}

func (w *ma1648Window) covers(off,n int64)[]byte{
	i:=off-w.first
	if i<0||i>int64(len(w.data))||n>int64(len(w.data))-i{return nil}
	return w.data[i:i+n]
}

// Use only spans of already fully scanned records. A failed speculative
// window is discarded, and the incumbent ReadAt still decides the result.
func (w *ma1648Window) prefetch(f *os.File, entries []packEntry, capRecord int64){
	if len(entries)<2{return}
	const maxSpan=32<<10
	endOf:=func(r packEntry)int64{
		n:=int64(r.stored)
		if n>capRecord{n=4}
		return int64(r.off)+n
	}
	first:=int64(entries[0].off)
	end:=endOf(entries[0])
	count:=1
	for _,e:=range entries[1:]{
		next:=endOf(e)
		if int64(e.off)-end>128||next-first>maxSpan{break}
		end=next
		count++
	}
	if count<2{return}
	w.data=slices.Grow(w.data[:0],int(end-first))[:end-first]
	w.first=first
	if _,err:=ma1648Read(f,w.data,first);err!=nil{w.data=w.data[:0]}
}

'''+q
old='''	var magic [4]byte
	for _, e := range entries {'''
new='''	var magic [4]byte
	var workspace ma1648Window
	for i, e := range entries {'''
assert q.count(old)==1;q=q.replace(old,new)
old='''		if _, err := f.ReadAt(magic[:], int64(e.off)); err != nil {
			return nil, err
		}'''
new='''		off:=int64(e.off)
		if ma1648Experiment!=0 && workspace.covers(off,4)==nil{
			workspace.prefetch(f,entries[i:],int64(512*ma1648Experiment))
		}
		if got:=workspace.covers(off,4);got!=nil{
			copy(magic[:],got)
		}else if _,err:=ma1648Read(f,magic[:],off);err!=nil{
			return nil,err
		}'''
assert q.count(old)==1;q=q.replace(old,new)
old='''		data := make([]byte, e.stored)
		if _, err := f.ReadAt(data, int64(e.off)); err != nil {
			return nil, err
		}'''
new='''		data:=make([]byte,e.stored)
		if got:=workspace.covers(off,int64(e.stored));got!=nil{
			// Keep unit data owned after a later window replaces its bytes.
			copy(data,got)
		}else if _,err:=ma1648Read(f,data,off);err!=nil{
			return nil,err
		}'''
assert q.count(old)==1;q=q.replace(old,new)
s=s[:a]+q+s[b:];p.write_text(s)
