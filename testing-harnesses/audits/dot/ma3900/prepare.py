from pathlib import Path
import sys
a,b,c,d=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3808","ma3900").replace("MA3808","MA3900")
s=s.replace("var ma3806Mode int\n","").replace("\tdefer func() { ma3806Mode = 0 }()\n","")
x="for mode := range 4 {\n\t\t\t\t\tma3806Mode = mode"
assert s.count(x)==1
s=s.replace(x,"for _, mode := range []int{0} {")
assert "ma3806Mode" not in s
s=s.replace('"bytes"','"bytes"\n "context"\n "errors"')
s+='\n'+c.read_text().replace('MA3838','MA3900')
s+='\n'+d.read_text().replace('MA3882','MA3900').replace('ma3882AppendClip','appendSectionClip')
s+='''
type ma3900Writer struct {
    n, bytes int
    outcome error
}
func (w *ma3900Writer)Write(b []byte)(int,error){
    w.n++;w.bytes+=len(b)
    if w.outcome!=nil{return 0,w.outcome}
    return len(b),nil
}
func TestMA3900Writer(t *testing.T) {
    blocks:=repTestBlocks(3,16<<10,3900)
    raw:=repTestCAR(blocks)
    p,e:=buildCAR(bytes.NewReader(raw),int64(len(raw)));mustOK(t,e)
    head,table,tail:=p.marshalParts()
    mem:=newRepMem()
    for _,b:=range blocks {mem.put(b)}
    recipe:=append(binary.AppendUvarint(nil,uint64(len(head))),head...)
    recipe=append(recipe,tail...)
    root:=mem.putRep(&repObject{Kind:repKindCAR,Size:int64(len(raw)),Recipe:recipe,Members:[]repMember{{Role:repStored,SHA:mem.put(table),Size:int64(len(table))}}})
    env:=&repEnv{Src:mem,Limits:repProdLimits}
    call,e:=env.open(root);mustOK(t,e)
    // Choose a live block payload interior independent of recipe header length.
    off:=p.refs[1].srcOff+318
    r,e:=repRangeReader(call,off,128);mustOK(t,e)
    if r==nil{t.Fatal("CAR range path not entered")}
    stop:=errors.New("fixture write stop")
    for _,err:=range []error{nil,stop}{
      w:=&ma3900Writer{outcome:err}
      got:=r(w)
      if got!=err || w.n!=1 || w.bytes!=128 {t.Fatal("section writer granularity or error changed")}
    }
    t.Log("MA3900 exact: clipped authenticated section writes once and preserves writer error")
}
'''
b.write_text(s)
