from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
def replace(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
replace("head   []uint32 // hash -> position+1",
    "labHeads []ma4146Head\n labHeadFold bool\n labHeadMap map[uint32]uint32\n head   []uint32 // hash -> position+1")
replace("m.prev[uint32(m.ins)&m.mask] = m.head[h]\n\t\tm.head[h] = uint32(m.ins) + 1",
    "m.prev[uint32(m.ins)&m.mask] = m.ma4146Swap(h,uint32(m.ins)+1)")
replace("p := m.head[m.hash(cur)]","p := m.ma4146Prev(m.hash(cur))")
# Existing 4140 generator is deliberately not composed onto any published
# engine patch; this follows after its test-only transform on pristine source.
replace("if ma4140Mode&3!=0{\n                    for _,bl",
        "if ma4140Mode&59!=0{\n                    for _,bl")
replace("if ma4140Mode&2!=0&&frameBytes>0&&frameBytes<=1<<20{\n                    rf.model=ma4140CompleteModel(fh.window,frameBytes)",
        """if ma4140Mode&56!=0&&frameBytes>=4&&frameBytes<=384<<10{
                    rf.model=ma4146Model(fh.window,frameBytes)
                }else if ma4140Mode&2!=0&&frameBytes>0&&frameBytes<=1<<20{
                    rf.model=ma4140CompleteModel(fh.window,frameBytes)""")
s+='''
type ma4146Head struct { key, pos uint32 }
func ma4146Model(window,span int64)*repZSmatchModel{
    if window<=0||window>repZSmodelMaxWindow{return nil}
    hb:=uint(10)
    for int64(1)<<hb<window&&hb<22{hb++}
    slots:=uint32(1)
    for int64(slots)<2*span{slots<<=1}
    if int64(slots)*8>=int64(1)<<hb*4{
        if ma4140Mode&2!=0{return ma4140CompleteModel(window,span)}
        return repZSnewMatchModel(window)
    }
    ringNeed:=window+2*repZSmaxBlock
    if ma4140Mode&2!=0{ringNeed=min(span,ringNeed)}
    ring:=uint32(1)
    for int64(ring)<ringNeed{ring<<=1}
    m:=&repZSmatchModel{window:window,hbits:hb,prev:make([]uint32,ring),mask:ring-1,lo:math.MaxInt64}
    if ma4140Mode&16!=0{m.labHeadMap=make(map[uint32]uint32,min(int(span),8192))
    }else{m.labHeads=make([]ma4146Head,slots);m.labHeadFold=ma4140Mode&32!=0}
    return m
}

func (m *repZSmatchModel) ma4146Swap(h,pos uint32)uint32{
    if m.labHeads!=nil{
        place:=h
        if m.labHeadFold{place^=place>>11}
        k,mask:=place*2654435761,uint32(len(m.labHeads)-1)
        for{
            p:=&m.labHeads[k&mask]
            if p.pos==0||p.key==h{old:=p.pos; p.key,p.pos=h,pos; return old}
            k++
        }
    }
    if m.labHeadMap!=nil{old:=m.labHeadMap[h];m.labHeadMap[h]=pos;return old}
    old:=m.head[h];m.head[h]=pos;return old
}
func (m *repZSmatchModel) ma4146Prev(h uint32)uint32{
    if m.labHeads!=nil{
        place:=h
        if m.labHeadFold{place^=place>>11}
        k,mask:=place*2654435761,uint32(len(m.labHeads)-1)
        for{
            p:=m.labHeads[k&mask]
            if p.pos==0||p.key==h{return p.pos}
            k++
        }
    }
    if m.labHeadMap!=nil{return m.labHeadMap[h]}
    return m.head[h]
}
'''
s=s.replace("int64(1)<<hb*4","(int64(1)<<hb)*4")
b.write_text(s)
