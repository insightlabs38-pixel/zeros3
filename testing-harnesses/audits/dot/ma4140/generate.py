"""Independent small-complete-frame reserves, test-enabled only."""
from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
def edit(start, stop, steps):
    global s
    i=s.index(start)
    j=s.index(stop,i+len(start))
    p=s[i:j]
    for old,new in steps:
        assert p.count(old)==1, old
        p=p.replace(old,new)
    s=s[:i]+p+s[j:]

edit("type repZShistory struct", "// exec runs the sequences",[
    ("total  int64 // bytes", "capHint int64 // complete short frame, only for this replay experiment\n total  int64 // bytes"),
    ("nb := make([]byte, keep, need+min(h.window, 16<<20)+4*repZSmaxBlock)",
     """reserve := need+min(h.window,16<<20)+4*repZSmaxBlock
     if h.capHint>=need && h.capHint<reserve { reserve=h.capHint }
     nb:=make([]byte,keep,reserve)""")
])
edit("func repZSReplayObserved(", "// Port source: zeros3-z3/zstdz3/skeleton.go",[
    ("units := bufio.NewReaderSize(unitStream, 1<<16)", """size:=1<<16
    if ma4140Mode&4!=0{
        // The tightly bounded bytes.Reader belongs to a validated SST or
        // other in-memory unit stream. Generic readers keep their buffer.
        if r,ok:=unitStream.(*bytes.Reader);ok{size=min(size,r.Len())}
    }
    units:=bufio.NewReaderSize(unitStream,size)"""),
    ("rf.model = repZSnewMatchModel(fh.window)", """var frameBytes int64
                if ma4140Mode&3!=0{
                    for _,bl:=range f.Blocks{frameBytes+=int64(bl.DecLen)}
                }
                if ma4140Mode&1!=0&&frameBytes>0&&frameBytes<=1<<20{
                    rf.hist.capHint=frameBytes
                }
                if ma4140Mode&2!=0&&frameBytes>0&&frameBytes<=1<<20{
                    rf.model=ma4140CompleteModel(fh.window,frameBytes)
                }else{rf.model=repZSnewMatchModel(fh.window)}"""),
    ("return n, nil\n}", """return n, nil
}

func ma4140CompleteModel(window,span int64)*repZSmatchModel{
    if window<=0||window>repZSmodelMaxWindow{return nil}
    hb:=uint(10)
    for int64(1)<<hb<window&&hb<22{hb++}
    size:=uint32(1)
    // Relative positions of the complete, validated short frame are
    // [0,span), so even without block slack they have distinct ring slots.
    // On a small advertised window keep the baseline ring if smaller.
    need:=min(span,window+2*repZSmaxBlock)
    for int64(size)<need{size<<=1}
    return &repZSmatchModel{window:window,hbits:hb,head:make([]uint32,1<<hb),prev:make([]uint32,size),mask:size-1,lo:math.MaxInt64}
}""")
])
b.write_text(s)
