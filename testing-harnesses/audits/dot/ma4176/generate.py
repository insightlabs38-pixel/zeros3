from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (e *repPQencoder) span(")
j=s.index("func (e *repPQencoder) streams(",i)
p=s[i:j]
needle="\tb, err := e.read(s.Off, s.Len)"
assert p.count(needle)==1
p=p.replace(needle,'''	if stride:=int64(ma4176FooterWidth.Load()); s.Kind==repPQSpanFooter&&stride==-8&&s.Len>8 {
         if err:=e.span(repPQSpan{Off:s.Off,Len:s.Len-8,Kind:repPQSpanGap});err!=nil{return err}
         return e.span(repPQSpan{Off:s.Off+s.Len-8,Len:8,Kind:repPQSpanGap})
    }
    if stride:=int64(ma4176FooterWidth.Load()); s.Kind==repPQSpanFooter&&stride>0&&s.Len>stride {
         for off,end:=s.Off,s.Off+s.Len; off<end; off+=stride{
            // Existing Frame and FrameComp recipes already tile adjacent opaque spans.
            if err:=e.span(repPQSpan{Off:off,Len:min(stride,end-off),Kind:repPQSpanGap});err!=nil{return err}
         }
         return nil
    }
'''+needle)
b.write_text(s[:i]+p+s[j:])
