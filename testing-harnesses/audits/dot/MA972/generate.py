from pathlib import Path
p=Path(__file__).resolve().parent
# Start from the MA971 experiment generator with the same-sized async control in both arms.
q=p.parent/'ma971'
s=(q/'src'/'zeros3.go').read_text()
s=s.replace('ma971Mode.Load() && call.Rep.Kind == repKindSQLite','call.Rep.Kind == repKindSQLite')
assert 'ma971Mode' not in s
idx=s.index('// primedReader hands')
extra='''// ma972Owned is published only after the complete local reader succeeds.
type ma972Owned struct{ bytes []byte }
func (r *ma972Owned) next()([]byte,error){
 if len(r.bytes)==0{return nil,io.EOF}
 b:=r.bytes;r.bytes=nil;return b,nil
}
func (r *ma972Owned) close(){r.bytes=nil}
type ma972Bounded struct{ out []byte;n int }
func (w *ma972Bounded) Write(p []byte)(int,error){
 if len(p)>len(w.out)-w.n {
  return 0, fmt.Errorf("%w: short SQLite staging size",errRepMismatch)
 }
 w.n+=copy(w.out[w.n:],p)
 return len(p),nil
}
func ma972Finish(n int,produce func(io.Writer)error)(*ma972Owned,error){
 w:=&ma972Bounded{out:make([]byte,n)}
 if err:=produce(w);err!=nil{return nil,err}
 if w.n!=n{return nil,fmt.Errorf("%w: short SQLite staging length",errRepMismatch)}
 return &ma972Owned{bytes:w.out},nil
}
'''
s=s[:idx]+extra+s[idx:]
a='''	produce = func(w io.Writer) error { defer done(); return inner(w) }
	rd := startRepStreamSized(src, produce, chunkCap)'''
assert s.count(a)==1
s=s.replace(a,'''	produce = func(w io.Writer) error { defer done(); return inner(w) }
 if ma972Mode.Load()&&chunkCap<=64<<10+1 {
   out,err:=ma972Finish(chunkCap-1,produce)
   src.close()
   if err!=nil{return nil,err}
   s.rep.rangeReads.Add(1)
   return out,nil
 }
 rd := startRepStreamSized(src,produce,chunkCap)''')
(p/'src'/'zeros3.go').write_text(s)
t=(q/'src'/'ma971_test.go').read_text().replace('MA971','MA972').replace('ma971','ma972')
t=t.replace('func TestMA972ShortStreamProof','func TestMA972BoundedFinish')
idx=t.index('func TestMA972BoundedFinish')
t=t[:idx]+'''
func TestMA972BoundedFinish(t *testing.T){
 want:=bytes.Repeat([]byte{71},4096)
 sentinel:=errors.New("local proof error")
 for _,mode:=range []string{"exact","error","short","long"}{
  got,e:=ma972Finish(len(want),func(w io.Writer)error{
   switch mode{
   case "error":_,_ = w.Write(want);return sentinel
   case "short":_,e:=w.Write(want[:len(want)-1]);return e
   case "long":_,e:=w.Write(append(bytes.Clone(want),0));return e
   default:_,e:=w.Write(want);return e
   }
  })
  if mode=="exact"{
   mustOK(t,e)
   b,e:=got.next();mustOK(t,e)
   if !bytes.Equal(want,b){t.Fatal("incorrect accepted buffer")}
   _,e=got.next();if !errors.Is(e,io.EOF){t.Fatal("expected terminal EOF")}
   got.close()
  }else if got!=nil||e==nil{t.Fatal("inexact buffer was visible",mode)}
 }
}
'''
(p/'src'/'ma972_test.go').write_text(t)
