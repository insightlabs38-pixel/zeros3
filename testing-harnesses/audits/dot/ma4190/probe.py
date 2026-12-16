from pathlib import Path
import re
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4176","MA4190")
s=s.replace('[]int32{0, -8, 16 << 10, 64 << 10}','[]int32{-8}')
assert s.count('[]int32{-8}')==1
s=s.replace('"sync/atomic"','')
s=re.sub(r"(?m)^.*(var ma4176FooterWidth atomic.Int32|ma4176FooterWidth.Store\().*\n","",s)
s+='''
func TestMA4190FooterBoundary(t *testing.T) {
    const threshold=16<<10
    for _,shape:=range []struct{which repPQSpanKind; n int; want []uint8}{
        {repPQSpanFooter,8,[]uint8{repPQSegFrame}},
        {repPQSpanFooter,threshold,[]uint8{repPQSegFrame}},
        {repPQSpanFooter,threshold+1,[]uint8{repPQSegFrameComp}},
        {repPQSpanFooter,threshold+8,[]uint8{repPQSegFrameComp}},
        {repPQSpanFooter,threshold+9,[]uint8{repPQSegFrameComp,repPQSegFrame}},
        {repPQSpanGap,threshold+9,[]uint8{repPQSegFrameComp}},
    }{
        raw:=make([]byte,shape.n)
        for i:=range raw{raw[i]=byte(i%251)}
        payloads:=map[repPQID][]byte{}
        e:=&repPQencoder{
            r:bytes.NewReader(raw),opt:&repPQOptions{FrameInline:threshold},
            rec:&repPQRecipe{Size:int64(len(raw))},members:map[repPQID]int{},seen:map[repPQID]bool{},
            st:&repPQStats{ClassBytes:map[string]int64{},ClassCount:map[string]int{}},
            user:func(_ string,id repPQID,b []byte)error{payloads[id]=bytes.Clone(b);return nil},
        }
        mustOK(t,e.span(repPQSpan{Off:0,Len:int64(len(raw)),Kind:shape.which}))
        if len(e.rec.Segs)!=len(shape.want){t.Fatal("wrong footer boundary",shape,len(e.rec.Segs))}
        var out []byte
        for i,a:=range e.rec.Segs{
           if a.Kind!=shape.want[i]{t.Fatal("wrong normalized threshold",shape,i,a.Kind)}
           if a.Kind==repPQSegFrame{out=append(out,a.Frame...)
           } else {out=append(out,payloads[e.digests[a.Member]]...)}
        }
        if !bytes.Equal(out,raw){t.Fatal("changed framing bytes",shape)}
    }
    t.Log("MA4190 exact: inline threshold, external body and non-footer boundaries")
}
'''
b.write_text(s)
