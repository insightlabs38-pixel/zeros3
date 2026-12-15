from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnRedo(');j=s.index('// txnSharedWaits',i)
v=s[i:j]
x='k := -1\n\tfor i := range units {'
y='''got := make([]byte, len(u.frames))
			if _, err := f.ReadAt(got, u.off); err != nil {
				return 0, err
			}'''
assert v.count(x)==v.count(y)==1
v=v.replace(x,'''k := -1
    mode:=ma3429RedoMode.Load()
    prefetchAllowed:=mode==2
    var scratch,win []byte
    winAt:=int64(-1)
    read:=func(dst []byte,off int64)(int,error){
        if ma3429Count.Reads.Load(){
            ma3429Count.N.Add(1);ma3429Count.B.Add(int64(len(dst)))
        }
        if ma3429FailWide.Load() && len(dst)>=32<<10{
            ma3429Count.Faults.Add(1)
            return 0,io.ErrUnexpectedEOF
        }
        return f.ReadAt(dst,off)
    }
    for i := range units {''')
v=v.replace(y,'''var got []byte
            if prefetchAllowed && (winAt<0||u.off<winAt||u.end()>winAt+int64(len(win))){
                edge:=u.end()
                for j:=i+1;j<len(units);j++{
                    next:=&units[j]
                    if next.off!=edge||next.end()>size||next.end()-u.off>128<<10 {break}
                    edge=next.end()
                }
                winAt=-1
                if edge>u.end(){
                    win=slices.Grow(win[:0],int(edge-u.off))[:edge-u.off]
                    if _,err:=read(win,u.off);err==nil{winAt=u.off}else{prefetchAllowed=false}
                }
            }
            if winAt>=0&&u.off>=winAt&&u.end()<=winAt+int64(len(win)){
                got=win[u.off-winAt:u.end()-winAt]
            }else{
               if mode==0{got=make([]byte,len(u.frames))}else{
                   scratch=slices.Grow(scratch[:0],len(u.frames))[:len(u.frames)]
                   got=scratch
               }
               if _,err:=read(got,u.off);err!=nil{return 0,err}
            }''')
tag='''var ma3429RedoMode atomic.Int32
var ma3429FailWide atomic.Bool
var ma3429Count struct{
    Reads atomic.Bool
    N,B,Faults atomic.Int64
}
'''
# Keep the original txnRedo documentation attached to txnRedo.
k=s.index('// txnRedo runs')
b.write_text(s[:k]+tag+'\n'+s[k:i]+v+s[j:])
