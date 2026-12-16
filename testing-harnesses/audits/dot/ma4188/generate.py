from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (e *repPQencoder) span(")
j=s.index("func (e *repPQencoder) streams(",i)
p=s[i:j]
needle="\tb, err := e.read(s.Off, s.Len)"
assert p.count(needle)==1
p=p.replace(needle,'''
    if mode:=ma4176FooterWidth.Load();s.Kind==repPQSpanFooter&&(mode==-16||mode==-24){
        const stride int64=16<<10
        end:=s.Off+s.Len
        bound:=end
        if mode==-24 {bound-=8}
        for off:=s.Off;off<bound;off+=stride{
            raw,err:=e.read(off,min(stride,bound-off))
            if err!=nil{return err}
            m,err:=e.component("frame",raw)
            if err!=nil{return err}
            e.rec.Segs=append(e.rec.Segs,repPQSeg{Kind:repPQSegFrameComp,Member:m,Len:int64(len(raw))})
        }
        if bound<end{return e.span(repPQSpan{Off:bound,Len:end-bound,Kind:repPQSpanGap})}
        return nil
    }
'''+needle)
b.write_text(s[:i]+p+s[j:])
