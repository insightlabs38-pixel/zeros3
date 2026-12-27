from pathlib import Path
import hashlib
p=Path('/tmp/zs-resume/studies/2141/final/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='8a915cd618cdf0be5d43bcc5f8414dff1362a3b5d19f6f25f6e96e4855835692'
a=s.index('// removeConsolidatedV2 removes');b=s.index('// removeNode removes',a);old=s[a:b]
helper='''// editConsolidatedV2 changes only relevant metadata entries of each
// retained ancestor (and, for a shape change, the node's own index).
// All updated indexes remain part of the same tree plan.
func (p *arrayPlan) editConsolidatedV2(at string,self bool,edit func(string,map[string]json.RawMessage)(bool,error)) error {
    base:=path.Dir(at)
    if self{base=at}
    for ;;base=path.Dir(base){
        if base=="."{base=""}
        name:=path.Join(base,".zmetadata")
        raw,err:=p.files.read(name)
        if err!=nil{return err}
        if raw!=nil{
            var doc map[string]json.RawMessage
            var format int
            var entries map[string]json.RawMessage
            if json.Unmarshal(raw,&doc)!=nil||json.Unmarshal(doc["zarr_consolidated_format"],&format)!=nil||format!=1||json.Unmarshal(doc["metadata"],&entries)!=nil||entries==nil{return arrayErr("%s: unsupported v2 consolidated metadata",name)}
            rel:=at
            if base!=""{if base==at{rel=""}else{rel=strings.TrimPrefix(at,base+"/")}}
            changed,err:=edit(rel,entries)
            if err!=nil{return err}
            if changed{
                updated,err:=json.Marshal(entries);if err!=nil{return err}
                doc["metadata"]=updated
                updated,err=json.Marshal(doc);if err!=nil{return err}
                p.files.put(name,updated,nil);p.res.Files++
            }
        }
        if base==""{return nil}
    }
}

func (p *arrayPlan) removeConsolidatedV2(at string) error {
    return p.editConsolidatedV2(at,false,func(rel string,entries map[string]json.RawMessage)(bool,error){
        changed:=false
        for k:=range entries{if k==rel||strings.HasPrefix(k,rel+"/"){delete(entries,k);changed=true}}
        return changed,nil
    })
}

// layoutV2Shape changes only shape while preserving the native layout's
// discard/fill contract. Physical cells which become newly visible from
// an externally clipped source are not allowed to resurrect old values.
func (p *arrayPlan) layoutV2Shape(a *arrayNode,l *ArrayLayout) error {
    if l.Shape==nil||l.Chunks!=nil||l.Inner!=nil||l.Unshard||len(l.Codecs)!=0||l.IndexAtStart!=nil{return arrayErr("v2 layout currently supports shape-only changes")}
    if len(l.Shape)!=len(a.shape){return arrayErr("the new shape has %d axes, the array %d",len(l.Shape),len(a.shape))}
    if slices.Equal(l.Shape,a.shape){return nil}
    for i,v:=range l.Shape{
        if v<0||v>math.MaxInt64-a.chunk[i]+1||a.shape[i]>math.MaxInt64-a.chunk[i]+1{return arrayErr("v2 shape is outside representable grid arithmetic")}
    }
    doc:=map[string]json.RawMessage{}
    for k,v:=range a.doc{doc[k]=v}
    shape,err:=json.Marshal(l.Shape);if err!=nil{return err}
    doc["shape"]=shape
    meta,err:=json.Marshal(doc);if err!=nil{return err}
    b,err:=parseArrayV2(a.path,meta,a.attrs,false)
    if err!=nil{return err};if b.opaque!=""{return arrayErr("v2 shape metadata: %s",b.opaque)}
    // Rewrite the direct node metadata and the same node in every present
    // valid consolidation. Existing unrelated metadata values are untouched.
    if err=p.editConsolidatedV2(a.path,true,func(rel string,entries map[string]json.RawMessage)(bool,error){
        k:=path.Join(rel,".zarray");entries[k]=meta
        if len(a.attrs)>0{ak:=path.Join(rel,".zattrs");if _,ok:=entries[ak];!ok{entries[ak]=a.attrs}}
        return true,nil
    });err!=nil{return err}
    p.files.put(path.Join(a.path,".zarray"),meta,nil);p.res.Files++
    if p.files.nodes==nil{p.files.nodes=map[string]*arrayNode{}}
    p.files.nodes[a.path]=b
    src:=&arrayFiles{rd:p.files.rd}
    old,err:=src.cells(a);if err!=nil{return err}
    newer,err:=src.cells(b);if err!=nil{return err}
    all:=map[string][]int64{}
    for _,c:=range old{all[a.fileOf(c)]=c}
    for _,c:=range newer{all[b.fileOf(c)]=c}
    for _,file:=range slices.Sorted(maps2Keys(all)){
        c:=all[file];at:=arrayOrigin(c,a.chunk)
        overlap:=make([]int64,len(at));full:=true;present:=true
        for i,x:=range at{
            n:=min(a.shape[i],b.shape[i])-x
            if n<=0{present=false;break}
            overlap[i]=min(a.chunk[i],n)
            if overlap[i]!=a.chunk[i]{full=false}
        }
        if !present{p.place(file,true,nil,nil);continue}
        if full{p.res.Kept++;continue}
        stored,err:=src.open(file);if err!=nil{return err};if stored==nil{continue}
        raw,err:=stored.readAt(0,stored.size());if err!=nil{return err}
        original,err:=a.chain.decode(raw,a.chunk,a.dtype);if err!=nil{return err}
        cleaned:=arrayFillOf(a.fill,arrayProd(a.chunk))
        zero,ones:=make([]int64,len(at)),slices.Repeat([]int64{1},len(at))
        arrayCopy(cleaned,a.chunk,zero,ones,original,a.chunk,zero,ones,overlap,a.dtype.size)
        if bytes.Equal(original,cleaned){p.res.Kept++;continue}
        if err=p.editCellFrom(b,c,true,func(_ []int64,_ func()([]byte,error))(arrayUnit,error){return arrayUnit{elems:cleaned},nil});err!=nil{return err}
    }
    return p.flushCells()
}

'''
s=s[:a]+helper+s[b:]
old='''if a.legacy {
		return arrayErr("v2 layout changes require a v2 metadata and consolidation rewrite")
	}'''
new='''if a.legacy {return p.layoutV2Shape(a,l)}'''
assert s.count(old)==1
s=s.replace(old,new,1);(Path(__file__).parent/'candidate.go').write_text(s)
