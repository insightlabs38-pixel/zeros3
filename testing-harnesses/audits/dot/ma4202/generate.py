from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (e *repPQencoder) span(")
j=s.index("func (e *repPQencoder) streams(",i)
p=s[i:j]
needle='if mode:=ma4176FooterWidth.Load();s.Kind==repPQSpanFooter&&(mode==-16||mode==-24){'
assert p.count(needle)==1
p=p.replace(needle,'''
    if mode:=ma4176FooterWidth.Load();s.Kind==repPQSpanFooter&&(mode==-32||mode==-40||mode==-48) {
        step:=int64(16<<10)
        if mode!=-32 {step=8<<10}
        body:=s.Len-8
        if body>0{
          cut:=body%step
          if mode==-48||cut==0{cut=min(step,body)}
          for off,end:=s.Off,s.Off+body;off<end;{
             n:=min(cut,end-off)
             raw,err:=e.read(off,n);if err!=nil{return err}
             m,err:=e.component("frame",raw);if err!=nil{return err}
             e.rec.Segs=append(e.rec.Segs,repPQSeg{Kind:repPQSegFrameComp,Member:m,Len:n})
             off+=n
             cut=step
          }
          return e.span(repPQSpan{Off:s.Off+body,Len:8,Kind:repPQSpanGap})
        }
    }
'''+needle)
b.write_text(s[:i]+p+s[j:])
