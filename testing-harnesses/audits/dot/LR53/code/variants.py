from pathlib import Path
s=Path("tmp/control/zeros3.go").read_text()
def put(v,s):
    p=Path("tmp",v,"zeros3.go");p.parent.mkdir(parents=True,exist_ok=True);p.write_text(s)
def scope(s,a,b,fn):
    i=s.index(a);j=s.index(b,i+len(a));return s[:i]+fn(s[i:j])+s[j:]
def extract(s, mode):
    a=s.index('func repPQdeltaLengths(')
    b=s.index('func repPQdecodeDeltaLength(',a)
    f=s[a:b]
    i=f.index('\t\t\tfor j := 0;')
    j=f.index('\n\t\t}',i)
    tail=f[i:j]
    # Preserve all existing outer count/structure checks, and consume unused
    # miniblock padding exactly as before. Only replace the unpack kernel.
    common="""last = int64(int32(uint32(last) + uint32(mind) + uint32(v)))
        if last < 0 { return nil,0,repPQcorrupt("negative delta length") }
        out = append(out,int(last))"""
    if mode=='refill' or mode=='hybrid':
        body="""            records := min(per,count-len(out))
            var acc uint64
            var have uint
            off := 0
            w:=uint(width)
            mask:=(uint64(1)<<w)-1
            for j:=0;j<records;j++ {
                if have<w {
                    if off+4<=len(packed) {
                        acc|=uint64(binary.LittleEndian.Uint32(packed[off:]))<<have
                        have+=32
                        off+=4
                    } else {
                        for have<w {
                            acc|=uint64(packed[off])<<have
                            off++
                            have+=8
                        }
                    }
                }
                v:=acc&mask
                acc>>=w
                have-=w
                COMMON
            }"""
    elif mode=='window':
        body="""            records:=min(per,count-len(out))
            w:=uint(width)
            mask:=(uint64(1)<<w)-1
            for j:=0;j<records;j++ {
                var v uint64
                if w!=0 {
                    at:=uint(j)*w
                    v=repPQdeltaWindow(packed[at/8:],at%8+w)>>(at%8)&mask
                }
                COMMON
            }"""
    elif mode=='lane':
        body="""            records:=min(per,count-len(out))
            w:=uint(width)
            mask:=(uint64(1)<<w)-1
            j:=0
            if w>0&&w<=16 {
                for j+4<=records {
                    at:=uint(j)*w
                    bits:=repPQdeltaWindow(packed[at/8:],at%8+4*w)>>(at%8)
                    // At 16 bits the group is byte aligned; at smaller
                    // widths at most 64 bits are touched, including skew.
                    for k:=0;k<4;k++ {
                        v:=bits&mask
                        bits>>=w
                        COMMON
                    }
                    j+=4
                }
            }
            for ;j<records;j++ {
                var v uint64
                if w!=0 {
                    at:=uint(j)*w
                    v=repPQdeltaWindow(packed[at/8:],at%8+w)>>(at%8)&mask
                }
                COMMON
            }"""
    else:raise ValueError(mode)
    body=body.replace('COMMON',common)
    if mode=='hybrid':
        a0=body.index('            var acc')
        width="""            if width==0 {
                for j:=0;j<records;j++ {
                    v:=uint64(0)
                    COMMON
                }
                continue
            }
            if width==8 || width==16 || width==32 {
                for j:=0;j<records;j++ {
                    var v uint64
                    switch width {
                    case 8: v=uint64(packed[j])
                    case 16:v=uint64(binary.LittleEndian.Uint16(packed[2*j:]))
                    case 32:v=uint64(binary.LittleEndian.Uint32(packed[4*j:]))
                    }
                    COMMON
                }
                continue
            }
""".replace('COMMON',common)
        body=body[:a0]+width+body[a0:]
    f=f[:i]+body+f[j:]
    if mode in ('lane','window'):
        f="""// Use an in-window load only; the checked tail needs at most eight bytes.
func repPQdeltaWindow(p []byte,bits uint)uint64{
    if len(p)>=8 { return binary.LittleEndian.Uint64(p) }
    var v uint64
    for i:=uint(0);i<(bits+7)/8;i++ {v|=uint64(p[i])<<(8*i)}
    return v
}

"""+f
    return s[:a]+f+s[b:]
def smallLengths(s):
    def fn(f):
        f=f.replace('([]int, int, error)','([]int32, int, error)',1).replace('make([]int, 0, count)','make([]int32, 0, min(count,16384))')
        f=f.replace('append(out, int(first))','append(out, int32(first))').replace('append(out, int(last))','append(out, int32(last))').replace('append(out,int(last))','append(out,int32(last))')
        return f
    s=scope(s,'func repPQdeltaLengths(', 'func repPQdecodeDeltaLength(',fn)
    return scope(s,'func repPQdecodeDeltaLength(', 'type repPQOptions struct',lambda f:f.replace('for _, n := range lengths {','for _, length := range lengths {\n n:=int(length)').replace('for i, n := range lengths {','for i, length := range lengths {\n n:=int(length)'))
def reserve(s):
    def fn(f):
        f=f.replace('pos := used\n','''pos := used
    if count>0 {
        r.buf=make([]byte,0,min(128<<10,len(b)-used+4*count))
        r.ends=make([]int,0,min(8192,count))
    }
''',1)
        f=f.replace('out := append([]byte(nil), prefix...)','''out := make([]byte,0,len(prefix)+max(0,len(r.buf)-4*r.n))
    out=append(out,prefix...)''',1)
        return f
    return scope(s,'func repPQdecodeDeltaLength(', 'type repPQOptions struct',fn)
for v in ('refill','lane','hybrid','window'):
    put(v,extract(s,v))
put('small',smallLengths(s));put('reserve',reserve(s))
put('batch',reserve(smallLengths(extract(s,'refill'))))

def directWidths(s):
    def fn(f):
        a=f.index('            var acc uint64')
        common="""last = int64(int32(uint32(last) + uint32(mind) + uint32(v)))
        if last < 0 { return nil,0,repPQcorrupt("negative delta length") }
        out = append(out,int(last))"""
        expanded="""            // Dispatch outside the value loop for common natural byte widths.
            switch width {
            case 0:
                for j:=0;j<records;j++ { v:=uint64(0); COMMON }
                continue
            case 8:
                for _,x:=range packed[:records] {v:=uint64(x);COMMON}
                continue
            case 16:
                for j:=0;j<records;j++ {v:=uint64(binary.LittleEndian.Uint16(packed[2*j:]));COMMON}
                continue
            case 32:
                for j:=0;j<records;j++ {v:=uint64(binary.LittleEndian.Uint32(packed[4*j:]));COMMON}
                continue
            }
""".replace('COMMON',common)
        return f[:a]+expanded+f[a:]
    return scope(s,'func repPQdeltaLengths(', 'func repPQdecodeDeltaLength(',fn)
put('special',reserve(smallLengths(directWidths(extract(s,'refill')))))
