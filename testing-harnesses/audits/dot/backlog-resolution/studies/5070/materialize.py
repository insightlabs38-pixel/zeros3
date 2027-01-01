from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('var deriveOps = map[string]int{"copy": 1, "unpack": 1, "parquet-project": 1}', 'var deriveOps = map[string]int{"copy": 1, "unpack": 1, "parquet-project": 1, "jsonl-project":1}')
rep('Projection *DeriveProjection `json:"projection,omitempty"`','Projection *DeriveProjection `json:"projection,omitempty"`\n JSONProjection *DeriveJSONProjection `json:"json_projection,omitempty"`')
rep('known: copy, unpack, parquet-project','known: copy, unpack, parquet-project, jsonl-project')
rep('if !names[strings.ToLower(st.Input)] {','''if st.Op=="jsonl-project" {
 if c.Version!=deriveProjectionVersion||st.JSONProjection==nil{return deriveErr("step %d: jsonl-project requires version 2 and json_projection",i)}
 p:=*st.JSONProjection
 if err:=p.canonical();err!=nil{return err}
 st.JSONProjection=&p
 }else if st.JSONProjection!=nil{return deriveErr("step %d: json_projection is for jsonl-project",i)}
 if !names[strings.ToLower(st.Input)] {''')
rep('Projection       *DeriveProjection `json:"Projection,omitempty"`','Projection       *DeriveProjection `json:"Projection,omitempty"`\n JSONProjection *DeriveJSONProjection `json:"JSONProjection,omitempty"`')
rep('s.To, s.Strip, s.Projection})','s.To, s.Strip, s.Projection,s.JSONProjection})')
rep('meta = string(b)\n\t\t\t} else {','''meta = string(b)
 }else if st.Op=="jsonl-project" {
 b,_:=json.Marshal(st.JSONProjection);meta=string(b)
 if st.JSONProjection.Codec=="gzip" {
 if strings.HasSuffix(strings.ToLower(f.rel),".gz")&&len(path.Base(f.rel))>3{target=treeJoin(st.To,f.rel[:len(f.rel)-3])}else{target=treeJoin(st.To,f.rel+".jsonl")}
 }
 } else {''')
rep('if st.Op == "parquet-project" || st.Projection != nil {','if st.Op == "parquet-project" || st.Projection != nil || st.Op=="jsonl-project" || st.JSONProjection!=nil {')
rep('opVersions := maps.Clone(deriveOps)','''opVersions := maps.Clone(deriveOps)
 if !slices.ContainsFunc(recipe.Steps,func(st DeriveStep)bool{return st.Op=="jsonl-project"}){delete(opVersions,"jsonl-project")}
''')
rep('if err := rn.unit(u); err != nil {','if err := rn.unit(ctx,u); err != nil {')
rep('func (rn *deriveRun) unit(u *derivePlanned) error {','func (rn *deriveRun) unit(ctx context.Context,u *derivePlanned) error {')
rep('err = rn.project(u, st.Projection)\n\t} else {','err = rn.project(u, st.Projection)\n }else if st.Op=="jsonl-project"{err=rn.jsonProject(ctx,u,st.JSONProjection)} else {')
rep('e := &deriveExpect{u: &u.deriveUnit, strip: st.Strip, want: want, explicit: map[string]bool{}}','''if st.Op=="jsonl-project" {
 en,e:=deriveJSONProof(u,st.JSONProjection);if e!=nil{diff("unit %s: %v",u.Path,e);continue}
 want[u.Target]=en;v.Decoded+=en.size;continue
 }
 e := &deriveExpect{u: &u.deriveUnit, strip: st.Strip, want: want, explicit: map[string]bool{}}''')
marker='// clone makes to what from is in the output: files share their extents, directories and links are made again.'
rep(marker,Path('studies/5070/implementation.go.txt').read_text()+'\n'+Path('studies/5070/stream.go.txt').read_text()+'\n'+marker)
Path(sys.argv[2]).write_text(s)
