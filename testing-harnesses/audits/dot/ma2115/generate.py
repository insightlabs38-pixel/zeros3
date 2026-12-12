from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func rgSourceDigest(');b=s.index('// rgSourceVerified',a)
q=s[a:b]
start=q.index('for _, name := range []string')
end=q.index('\n\tfset :=',start)
stock=q[start:end]
helper='''var ma2115Mode atomic.Int32

func ma2115Spans(src []byte) ([]byte, bool) {
    type cut struct{ start, from, to int }
    var cuts [2]cut
    for i, name := range []string{"rgProducerSums", "rgProducerSource"} {
        prefix, suffix := []byte("// BEGIN "+name+"\\n"), []byte("\\n// END "+name)
        x := bytes.Index(src, prefix)
        if x<0 {return nil,false}
        y := bytes.Index(src[x:],suffix)
        if y<len(prefix) {return nil,false}
        cuts[i]=cut{x,x+len(prefix),x+y}
    }
    if cuts[1].start<cuts[0].start {cuts[1],cuts[0]=cuts[0],cuts[1]}
    first,second:=cuts[0],cuts[1]
    if first.to>second.start {return nil,false}
    out:=make([]byte,0,len(src)-(first.to-first.from)-(second.to-second.from))
    out=append(out,src[:first.from]...)
    out=append(out,src[first.to:second.from]...)
    out=append(out,src[second.to:]...)
    return out,true
}

'''
q=q[:start]+'if joined,ok:=ma2115Spans(src); ma2115Mode.Load()&1!=0 && ok { src=joined } else {\n'+stock+'\n}\n'+q[end:]
# Keep stock arm free of copy construction. Empty joined below follows
# the original sequential scanner, including overlapping comment markers.
q=q.replace('if joined,ok:=ma2115Spans(src); ma2115Mode.Load()&1!=0 && ok { src=joined } else {','''var joined []byte
if ma2115Mode.Load()&1!=0 {joined,_=ma2115Spans(src)}
if joined!=nil {src=joined} else {''')
old='var b []byte\n\tfor {'
assert q.count(old)==1
q=q.replace(old,'''var b []byte
    var scratch [32<<10]byte
    buffer:=scratch[:0]
    batched:=ma2115Mode.Load()&2!=0
    for {''')
old='h.Write(append(b, lit...))'
assert q.count(old)==1
q=q.replace(old,'''if batched {
            if cap(buffer)-len(buffer)<len(b)+len(lit) {
                h.Write(buffer)
                buffer=buffer[:0]
            }
            if len(b)+len(lit)>cap(buffer) {
                h.Write(b)
                h.Write([]byte(lit))
            } else {
                buffer=append(buffer,b...)
                buffer=append(buffer,lit...)
            }
        } else {
            h.Write(append(b,lit...))
        }''')
old='h.Sum(out[:0])'
assert q.count(old)==1
q=q.replace(old,'if batched {h.Write(buffer)}\n'+old)
p.write_text(s[:a]+helper+q+s[b:])
