from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b)
rep('deriveVersion    = 1 // of recipes, requests and records','deriveVersion    = 1 // original recipes, requests and records\n deriveProjectionVersion = 2')
rep('var deriveOps = map[string]int{"copy": 1, "unpack": 1}','var deriveOps = map[string]int{"copy": 1, "unpack": 1, "parquet-project": 1}')
rep('Strip   int      `json:"strip,omitempty"` // unpack: leading components of members\' paths that are dropped, as tar --strip-components','Strip   int      `json:"strip,omitempty"` // unpack: leading components of members\' paths that are dropped, as tar --strip-components\n Projection *DeriveProjection `json:"projection,omitempty"`')
rep('if c.Version != deriveVersion {\n\t\treturn deriveErr("recipe version %d (this build reads %d)", c.Version, deriveVersion)','if c.Version != deriveVersion && c.Version != deriveProjectionVersion {\n        return deriveErr("recipe version %d (this build reads 1 and 2)",c.Version)')
rep('return deriveErr("step %d: operator %q (known: copy, unpack)", i, st.Op)','return deriveErr("step %d: operator %q (known: copy, unpack, parquet-project)", i, st.Op)')
rep('if !names[strings.ToLower(st.Input)] {','''if st.Op=="parquet-project" {
            if c.Version!=deriveProjectionVersion||st.Projection==nil{return deriveErr("step %d: parquet-project needs recipe version 2 and projection",i)}
            p:=*st.Projection
            p.Columns=slices.Clone(p.Columns);p.Groups=slices.Clone(p.Groups)
            slices.Sort(p.Columns)
            for j,name:=range p.Columns { if name==""||(j>0&&name==p.Columns[j-1]){return deriveErr("step %d: empty or duplicate projection column",i)} }
            for j,g:=range p.Groups{if g<0||(j>0&&g<=p.Groups[j-1]){return deriveErr("step %d: projection groups must be ordered and distinct",i)}}
            st.Projection=&p
        }else if st.Projection!=nil{return deriveErr("step %d: projection is for parquet-project",i)}
        if !names[strings.ToLower(st.Input)] {''')
# Exact old recipe identity must remain byte identical when Projection is nil.
rep('To               string\n\t\tStrip            int\n\t}', 'To               string\n\t\tStrip            int\n        Projection *DeriveProjection `json:"Projection,omitempty"`\n\t}')
rep('Format string\n\t\tInputs []in\n\t\tSteps  []step\n\t}{Format: deriveFormat}', 'Format string\n        Version int `json:"Version,omitempty"`\n\t\tInputs []in\n\t\tSteps  []step\n\t}{Format: deriveFormat}\n    if c.Version!=deriveVersion{v.Version=c.Version}')
rep('step{strings.ToLower(s.Input), s.Op, deriveOps[s.Op], s.Include, s.Exclude, s.To, s.Strip}', 'step{strings.ToLower(s.Input), s.Op, deriveOps[s.Op], s.Include, s.Exclude, s.To, s.Strip,s.Projection}')
rep('meta = fmt.Sprintf("%o %d %d %d", f.info.Mode, f.info.UID, f.info.GID, f.info.Mtime.UnixNano())\n\t\t\t} else {','meta = fmt.Sprintf("%o %d %d %d", f.info.Mode, f.info.UID, f.info.GID, f.info.Mtime.UnixNano())\n            }else if st.Op=="parquet-project"{b,_:=json.Marshal(st.Projection);meta=string(b)\n\t\t\t} else {')
rep('if r.Version != deriveVersion {\n\t\treturn nil, fmt.Errorf("derive: record version %d is not supported (this build reads %d)", r.Version, deriveVersion)\n\t}', 'if r.Version != deriveVersion && r.Version != deriveProjectionVersion {\n        return nil,fmt.Errorf("derive: record version %d is not supported (this build reads 1 and 2)",r.Version)\n    }\n    if r.Version==deriveProjectionVersion{if r.Recipe.Version!=r.Version{return nil,deriveErr("projection recipe/record version mismatch")};if e:=r.Recipe.check();e!=nil{return nil,e};if r.Recipe.id()!=r.RecipeID{return nil,deriveErr("projection recipe identity mismatch")};for _,st:=range r.Recipe.Steps{if r.Operators[st.Op]!=deriveOps[st.Op]{return nil,deriveErr("projection operator version mismatch")}}}else{for _,st:=range r.Recipe.Steps{if st.Op=="parquet-project"||st.Projection!=nil{return nil,deriveErr("projection requires record version 2")}}}')
rep('rn.rec = &DeriveRecord{Format: deriveFormat, Version: deriveVersion,','opVersions:=maps.Clone(deriveOps)\n if recipe.Version==deriveVersion{delete(opVersions,"parquet-project")}\n rn.rec = &DeriveRecord{Format: deriveFormat, Version: recipe.Version,')
rep('Operators: maps.Clone(deriveOps), Inputs: rn.in.res','Operators: opVersions, Inputs: rn.in.res')
rep('u.Files, u.Bytes = 1, u.src.info.Size\n\t} else {','u.Files, u.Bytes = 1, u.src.info.Size\n    }else if st.Op=="parquet-project"{err=rn.project(u,st.Projection)\n\t} else {')
rep('e := &deriveExpect{u: &u.deriveUnit, strip: st.Strip, want: want, explicit: map[string]bool{}}','''if st.Op=="parquet-project"{en,e:=deriveProjectionProof(u,st.Projection);if e!=nil{diff("unit %s: %v",u.Path,e);continue};want[u.Target]=en;v.Decoded+=en.size;continue}
        e := &deriveExpect{u: &u.deriveUnit, strip: st.Strip, want: want, explicit: map[string]bool{}}''')
marker='// clone makes to what from is in the output: files share their extents, directories and links are made again.'
rep(marker,Path('studies/5064/implementation.go.txt').read_text()+'\n'+marker)
Path(sys.argv[2]).write_text(s)
