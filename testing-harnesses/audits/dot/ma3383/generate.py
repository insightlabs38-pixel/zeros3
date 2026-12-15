from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (s *Store) txnSharedView(')
j=s.index('// txnSharedExtend waits',i)
v=s[i:j]
p=v.index('\t// Units the view covers')
q=v.index('\tfor i := range units',p)
before=v[p:q]
assert before.count('covered :=')==1
# Both lab arms call the same comparison. The test instruments bytes/read
# at the ReaderAt seam, not a system-wide or open/replay timing proxy.
v=v[:p]+'''    var win ma3383Coverage
'''+v[q:]
v=v.replace('if ok, err := covered(u); err != nil || !ok {','if ok, err := win.covered(jl, units, i, v, ma3383CoverageMode.Load()); err != nil || !ok {')
probe='''
var ma3383CoverageMode atomic.Int32
type ma3383Coverage struct{
    win []byte
    at int64
}
func (w *ma3383Coverage) covered(jl io.ReaderAt,units []txnUnit,i int,v int64,mode int32)(bool,error){
    u:=&units[i]
    if len(w.win)==0||u.off<w.at||u.end()>w.at+int64(len(w.win)){
        n:=max(int64(len(u.frames)),min(txnReadWindow,v-u.off))
        if mode!=0 {
            limit:=u.off+n
            tail:=u.end()
            for k:=i+1;k<len(units);k++{
                next:=&units[k]
                if next.end()>limit||(mode==2&&next.off-tail>txnReadGap){break}
                tail=next.end()
            }
            n=tail-u.off
        }
        w.win=slices.Grow(w.win[:0],int(n))[:n]
        if _,err:=jl.ReadAt(w.win,u.off);err!=nil {
            w.win=w.win[:0]
            if errors.Is(err,io.EOF){return false,nil}
            return false,err
        }
        w.at=u.off
    }
    return bytes.Equal(w.win[u.off-w.at:u.end()-w.at],u.frames),nil
}
'''
b.write_text(s[:i]+v+probe+s[j:])
