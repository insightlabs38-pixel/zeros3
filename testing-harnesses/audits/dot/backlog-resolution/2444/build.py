from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type ExpMemberDiff struct {');b=s.index('\n}',a)
# Public report only. Content status/identities and stored capsules unchanged.
s=s[:b]+'''
 ProvenanceChanges []string `json:"provenance_changes,omitempty"` // independent of file/meaning status; declared and recorded evidence
'''+s[b:]
a=s.index('func expCompareWith(');b=s.index('\n}\n',a)+2
orig=s[a:b]
q='\t\tm := ExpMemberDiff{Member: p.Member, Role: q.Role, Physical: p.Physical == q.Physical, Logical: p.Logical == q.Logical}'
assert orig.count(q)==1
f=orig.replace(q,q+'''
        m.ProvenanceChanges=expCompareProvenance(a.role(p.Member),b.role(q.Member),p.Provenance,q.Provenance)
''',1)
helper='''
// expCompareProvenance reports changed declarations and recorded evidence
// even where the produced files and their meaning are exactly unchanged.
// These are descriptions of the capsule's promises, not cache eligibility
// or proof that an arbitrary builder ran.
func expCompareProvenance(a,b ExperimentRole,p,q *ExpProvenance)(out []string) {
 if a.Builder!=b.Builder{out=append(out,"builder")}
 if !slices.Equal(a.From,b.From){out=append(out,"declared_materials")}
 if (p==nil)!=(q==nil) {return append(out,"recorded_provenance")}
 if p==nil{return out}
 if p.Builder!=q.Builder && a.Builder==b.Builder{out=append(out,"recorded_builder")}
 if !slices.Equal(p.From,q.From) && slices.Equal(a.From,b.From){out=append(out,"recorded_material_order")}
 // Compare exact material records by member, not order, separately from
 // the declared dependency order. Multiple records are retained.
 sortMaterials:=func(m []ExpMaterial)[]ExpMaterial{
  x:=slices.Clone(m)
  slices.SortFunc(x,func(a,b ExpMaterial)int{
   return cmp.Or(strings.Compare(a.Member,b.Member),strings.Compare(a.Physical,b.Physical),strings.Compare(a.Logical,b.Logical),strings.Compare(a.Check,b.Check),cmp.Compare(a.Files,b.Files),cmp.Compare(a.Found,b.Found))
  })
  return x
 }
 if !slices.Equal(sortMaterials(p.Materials),sortMaterials(q.Materials)){out=append(out,"recorded_materials")}
 return out
}
'''
s=s[:a]+f+helper+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport("slices";"strings")\n'+orig.replace('expCompareWith(', 'stockExpCompareWith2444(',1)+'\n')
