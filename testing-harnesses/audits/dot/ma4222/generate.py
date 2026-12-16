from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (e *repPQencoder) span(');j=s.index('func (e *repPQencoder) streams(',i)
p=s[i:j]
x='if mode := ma4176FooterWidth.Load(); s.Kind == repPQSpanFooter && (mode == -32 || mode == -40 || mode == -48 || mode == -64) {'
assert p.count(x)==1
p=p.replace(x,'''if ma4176FooterWidth.Load()==-80 && s.Kind==repPQSpanFooter && s.Len>64<<10 {
        const step int64=64<<10
        const tail int64=(16<<10)-8
        body:=s.Len-8
        prefix:=body-tail
        add:=func(off,n int64)error{
            raw,e1:=e.read(off,n)
            if e1!=nil{return e1}
            m,e1:=e.component("frame",raw)
            if e1!=nil{return e1}
            e.rec.Segs=append(e.rec.Segs,repPQSeg{Kind:repPQSegFrameComp,Member:m,Len:n})
            return nil
        }
        off:=s.Off
        if head:=prefix%step;head!=0{
            if err:=add(off,head);err!=nil{return err}
            off+=head
        }
        for off<s.Off+prefix{
            if err:=add(off,step);err!=nil{return err}
            off+=step
        }
        if err:=add(off,tail);err!=nil{return err}
        return e.span(repPQSpan{Off:s.Off+body,Len:8,Kind:repPQSpanGap})
    }
    '''+x)
b.write_text(s[:i]+p+s[j:])
