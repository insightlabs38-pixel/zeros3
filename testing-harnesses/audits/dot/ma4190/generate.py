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
    // A client may read just the terminal length and magic. Keep an
    // already-external footer body external and store only its trailer
    // in the authenticated recipe; small and non-footer frames are unchanged.
    const trailer int64=8
    if s.Kind==repPQSpanFooter && s.Len-trailer>int64(e.opt.FrameInline){
        body:=s.Len-trailer
        if err:=e.span(repPQSpan{Off:s.Off,Len:body,Kind:repPQSpanGap});err!=nil{return err}
        return e.span(repPQSpan{Off:s.Off+body,Len:trailer,Kind:repPQSpanGap})
    }
'''+needle)
b.write_text(s[:i]+p+s[j:])
