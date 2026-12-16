
// MA4224: fixed decoded base intervals for simple, verified ZN7 reference
// geometry. The graph still prices the selected base's own representation.
func ma4224BaseSpans(g *rgGraph,bases []int32,obj *ncNumcoreObject)([]rgCopy,[]int64,bool){
    if len(obj.T)>ma4208Units || len(bases)!=len(obj.Bases) || len(obj.Aux)!=0{return nil,nil,false}
    layouts:=make([]*ncNumcoreLayout,len(bases))
    for i,u:=range bases{
        inf:=g.zn7Info(u)
        if inf==nil||inf.lay==nil||g.nodes[u].sha!=[32]byte(obj.Bases[i].ID) || inf.lay.Size!=obj.Bases[i].Len {return nil,nil,false}
        layouts[i]=inf.lay
    }
    var spans []rgCopy
    var lengths []int64
    var analyzed int
    add:=func(start,end,off,n int64,which int32)bool{
        if end<=start || n<=0 || len(spans)>=ma4208Units {return false}
        spans=append(spans,rgCopy{start,end-start,off,which})
        lengths=append(lengths,n)
        return true
    }
    var gapOff,gapN int64
    if obj.GapMode==1 {
        if int(obj.GapSlot)>=len(layouts){return nil,nil,false}
        source:=layouts[obj.GapSlot]
        p:=int64(0)
        for i:=0;i<=len(source.T);i++{
            next:=source.Size
            if i<len(source.T){next=source.T[i].Off}
            if next>p{
                // Support one contiguous original gap in the base; all
                // target gaps depend on the same computed gap payload.
                if gapN>0{return nil,nil,false}
                gapOff,gapN=p,next-p
            }
            if i<len(source.T){p=source.T[i].Off+source.T[i].Len}
        }
        if gapN==0{return nil,nil,false}
    }else if obj.GapMode!=0 {return nil,nil,false}
    prev:=int64(0)
    for i:=0;i<=len(obj.T);i++{
        off:=obj.FileLen
        if i<len(obj.T){off=obj.T[i].Off}
        if gapN>0 && off>prev && !add(prev,off,gapOff,gapN,int32(obj.GapSlot)){return nil,nil,false}
        if i==len(obj.T){break}
        t:=&obj.T[i]
        prev=t.Off+t.Len
        analyzed+=len(t.W)
        if analyzed>ma4208Units{return nil,nil,false}
        for j,w:=range t.W{
            if w.Mode==ncNumcoreMRaw || w.Mode==ncNumcoreMDirect{continue}
            if (w.Mode!=ncNumcoreMCopy&&w.Mode!=ncNumcoreMPred)||t.Q!=nil||t.Ref==nil||t.Ref.Perm.Kind!=0||int(t.Ref.Slot)>=len(layouts){return nil,nil,false}
            lay:=layouts[t.Ref.Slot]
            if int(t.Ref.TIdx)>=len(lay.T){return nil,nil,false}
            b:=lay.T[t.Ref.TIdx]
            unit,bw:=int64(t.unit()),int64(1)
            if t.DT.IsFloat(){
                if !b.DT.IsFloat(){return nil,nil,false}
                bw=int64(b.DT.Width())
            }else if b.DT!=t.DT{return nil,nil,false}
            lo,n:=t.winBytes(int64(j))
            if unit<=0 || lo%unit!=0 || n%unit!=0{return nil,nil,false}
            if lo/unit>b.Len/bw || n/unit>b.Len/bw-lo/unit {return nil,nil,false}
            at,take:=lo/unit*bw,n/unit*bw
            if at<0 || at>b.Len || take>b.Len-at || !add(t.Off+lo,t.Off+lo+n,b.Off+at,take,int32(t.Ref.Slot)){return nil,nil,false}
        }
    }
    return spans,lengths,true
}
