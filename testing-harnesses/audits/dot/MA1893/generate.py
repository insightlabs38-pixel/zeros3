"""Test-only bounded reverse join over representation root names."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func (s *Store) verifyRepresentationsDeep(")
j=s.index("// retireFaultyRepresentations",i)
v=s[i:j]
needle="uuids := slices.Sorted(maps.Keys(rr.ReferencedManifests))"
assert v.count(needle)==1
v=v.replace(needle,"""var uuids []string
 picked:=false
 if ma1893Mode!=0 {uuids,picked=s.ma1893Roots(rr.ReferencedManifests)}
 if !picked {uuids=slices.Sorted(maps.Keys(rr.ReferencedManifests))}""")
v=v.replace("root, err := s.loadRepRoot(uuid)","ma1893Opens.Add(1)\n root, err := s.loadRepRoot(uuid)")
pre='''
var ma1893Mode int
var ma1893Opens atomic.Int64

func (s *Store) ma1893Roots(live map[string]bool)([]string,bool){
 if len(live)<64{return nil,false}
 f,err:=os.Open(s.repRootsDir())
 if os.IsNotExist(err){return nil,true}
 if err!=nil{return nil,false}
 defer f.Close()
 bound:=min(4096,len(live)/4)
 out:=map[string]struct{}{}
 for count:=0; ; {
  entries,e:=f.ReadDir(min(128,bound-count+1))
  count+=len(entries)
  if count>bound{return nil,false}
  for _,x:=range entries{
   if x.IsDir(){continue}
   if u,ok:=validRepRootName(x.Name());ok&&live[u]{out[u]=struct{}{}}
  }
  if errors.Is(e,io.EOF){return slices.Sorted(maps.Keys(out)),true}
  if e!=nil{return nil,false}
 }
}

'''
p.write_text(s[:i]+pre+v+s[j:])
