from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnRedo(');j=s.index('// txnSharedWaits',i)
v=s[i:j]
x=v.index('\tk := -1\n\tfor i := range units')
y=v.index('\n\tif k < 0 {',x)
head=v[:x]+'''\tk, err := txnFirstMissingFrame(f, units, size, sealed)
    if err!=nil{return 0,err}'''
helper='''// txnFirstMissingFrame compares every present unsealed unit, returning the
// first missing or contradictory one. Only contiguous complete units can
// share a read window; a failed wide read never changes error precedence.
func txnFirstMissingFrame(f io.ReaderAt, units []txnUnit, size,sealed int64)(int,error){
    var scratch,win []byte
    winAt:=int64(-1)
    prefetch:=true
    const windowMax=128<<10
    for i:=range units{
        u:=&units[i]
        if u.end()<=sealed{continue}
        if u.off<sealed{
            return -1,fmt.Errorf("txn redo: unit at %d crosses the sealed journal end %d",u.off,sealed)
        }
        if u.end()>size{return i,nil}
        if prefetch&&(winAt<0||u.off<winAt||u.end()>winAt+int64(len(win))){
            edge:=u.end()
            for j:=i+1;j<len(units);j++{
                next:=&units[j]
                end:=next.end()
                if next.off!=edge||end<=edge||end>size||end-u.off>windowMax{break}
                edge=end
            }
            winAt=-1
            if edge>u.end(){
                win=slices.Grow(win[:0],int(edge-u.off))[:edge-u.off]
                if _,err:=f.ReadAt(win,u.off);err==nil{winAt=u.off}else{prefetch=false}
            }
        }
        var got []byte
        if winAt>=0&&u.off>=winAt&&u.end()<=winAt+int64(len(win)){
            got=win[u.off-winAt:u.end()-winAt]
        }else{
            scratch=slices.Grow(scratch[:0],len(u.frames))[:len(u.frames)]
            got=scratch
            if _,err:=f.ReadAt(got,u.off);err!=nil{return -1,err}
        }
        if !bytes.Equal(got,u.frames){return i,nil}
    }
    return -1,nil
}

'''
b.write_text(s[:i]+head+v[y:]+helper+s[j:])
