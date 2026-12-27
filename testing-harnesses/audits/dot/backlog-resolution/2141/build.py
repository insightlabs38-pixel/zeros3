from pathlib import Path
import hashlib
p=Path('/tmp/zs-resume/studies/2110/final/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='b8fc61ea673101b9a629ba5ca8c51bc633dcb40e2dee1776c527bd2ddf922231'
a=s.index('// removeNode removes a node and everything below it.')
helper='''// removeConsolidatedV2 removes entries of a v2 subtree from every retained
// ancestor consolidation. All files are staged in the same tree plan.
func (p *arrayPlan) removeConsolidatedV2(at string) error {
 for base:=path.Dir(at);;base=path.Dir(base){
  if base=="."{base=""}
  name:=path.Join(base,".zmetadata")
  raw,err:=p.files.read(name)
  if err!=nil{return err}
  if raw!=nil{
   var doc map[string]json.RawMessage
   var format int
   var entries map[string]json.RawMessage
   if json.Unmarshal(raw,&doc)!=nil||json.Unmarshal(doc["zarr_consolidated_format"],&format)!=nil||format!=1||json.Unmarshal(doc["metadata"],&entries)!=nil||entries==nil{
    return arrayErr("%s: unsupported v2 consolidated metadata",name)
   }
   rel:=at
   if base!=""{rel=strings.TrimPrefix(at,base+"/")}
   changed:=false
   for k:=range entries{
    if k==rel||strings.HasPrefix(k,rel+"/"){delete(entries,k);changed=true}
   }
   if changed{
    updated,err:=json.Marshal(entries)
    if err!=nil{return err}
    doc["metadata"]=updated
    updated,err=json.Marshal(doc)
    if err!=nil{return err}
    p.files.put(name,updated,nil)
    p.res.Files++
   }
  }
  if base==""{return nil}
 }
}

'''
old='''if n.legacy {
		return arrayErr("v2 node removal requires a v2 metadata and consolidation rewrite")
	}'''
new='''if n.legacy {
        if err:=p.removeConsolidatedV2(at);err!=nil{return err}
    }'''
assert s.count(old)==1
t=(s[:a]+helper+s[a:]).replace(old,new,1)
d=Path(__file__).parent;(d/'candidate.go').write_text(t)
