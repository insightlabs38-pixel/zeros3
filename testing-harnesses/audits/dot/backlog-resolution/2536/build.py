from pathlib import Path
import hashlib,difflib
p=Path(__file__).parent;base=Path('/workspace/scratch/59970b1bf780/zs-2536-src/zeros3.go')
assert hashlib.sha256(base.read_bytes()).hexdigest()=='ceb2ae632ec7af6e168ee935aaf72de5790bff09740cfd37a84f72fb5fe2aa02'
orig=base.read_text();s=orig
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
s=s.replace('c.FormatVersion == protClassVersion || c.FormatVersion == protGroupClassVersion','c.FormatVersion == protClassVersion || c.FormatVersion == protGroupClassVersion || c.FormatVersion == protWidthClassVersion')
s=s.replace('c.FormatVersion != protClassVersion && c.FormatVersion != protGroupClassVersion','c.FormatVersion != protClassVersion && c.FormatVersion != protGroupClassVersion && c.FormatVersion != protWidthClassVersion')
rep('c.FormatVersion > protGroupClassVersion','c.FormatVersion > protWidthClassVersion')
rep('versions 4 and 5 are configurations','versions 4 through 6 are configurations')
rep('group-class configuration version disagrees','scoped class configuration version disagrees')
rep('limit = c.classGroupDataLimit(n.m, n.groups)\n\t}\n\tbest :=', 'limit = c.classGroupDataLimit(n.m, n.groups)\n\t}\n if n.maxData>0 {limit=min(limit,n.maxData)}\n\tbest :=')
rep('groups: rec.Groups[id]}','groups: rec.Groups[id], maxData:rec.MaxData[id]}')
rep('groupLoss := flags.Int("groups", 0, "class: minimum declared failure groups any loss of which its packs must survive (domains only)")','groupLoss := flags.Int("groups", 0, "class: minimum declared failure groups any loss of which its packs must survive (domains only)")\n maxData:=flags.Int("max-data",0,"class: maximum data columns in its protected packs (0 uses normal geometry)")')
rep('if *groupLoss != 0 && args[0] != "class" {\n\t\tlog.Fatal("zeros3: -groups belongs to protect class")','if (*groupLoss != 0 || *maxData!=0) && args[0] != "class" {\n\t\tlog.Fatal("zeros3: -groups and -max-data belong to protect class")')
rep('Groups: *groupLoss}, *remove)','Groups: *groupLoss, MaxData:*maxData}, *remove)')
rep('protGroupClassVersion = 5','protWidthClassVersion=6 // explicit repair-width tradeoff\n protGroupClassVersion = 5')
rep('Groups int    `json:"groups,omitempty"` // minimum guaranteed declared group losses','Groups int    `json:"groups,omitempty"` // minimum guaranteed declared group losses\n MaxData int `json:"max_data,omitempty"` // explicit maximum data columns (0 is automatic)')
rep('groups int\n}', 'groups int\n maxData int\n}')
rep('return protNeed{m: max(n.m, o.m), whole: n.whole || o.whole, groups: max(n.groups, o.groups)}','''width:=n.maxData
 if width==0 || o.maxData>0&&o.maxData<width {width=o.maxData}
 return protNeed{m:max(n.m,o.m),whole:n.whole||o.whole,groups:max(n.groups,o.groups),maxData:width}''')
rep('return g.m >= n.m && (!local || !n.whole || g.k <= g.m)','return g.m>=n.m && (!local || !n.whole || g.k<=g.m) && (n.maxData==0 || g.k<=n.maxData)')
rep('groups: cl.Groups}', 'groups:cl.Groups,maxData:cl.MaxData}')
s=s.replace('groups: c.Groups}', 'groups:c.Groups,maxData:c.MaxData}')
rep('''for _, cl := range classes {
		if cl.Groups != 0 {
			return protGroupClassVersion
		}
	}
	return protClassVersion''','''version:=protClassVersion
 for _,cl:=range classes {
  if cl.MaxData!=0{return protWidthClassVersion}
  if cl.Groups!=0{version=protGroupClassVersion}
 }
 return version''')
rep('case cl.Groups < 0','case cl.MaxData<0 || cl.MaxData>protMaxData || cl.MaxData>0&&cl.M==0:\n return fmt.Errorf("protect: %s: max_data must be 0..%d and requires positive parity when explicit",cl.Root,protMaxData)\n case cl.Groups < 0')
rep('Groups   map[string]int `json:"groups,omitempty"` // explicit declared group-loss promises','Groups   map[string]int `json:"groups,omitempty"` // explicit declared group-loss promises\n MaxData map[string]int `json:"max_data,omitempty"` // explicit data-column width')
rep('r.Packs[id] = n.m\n\t\tif n.groups != 0','r.Packs[id] = n.m\n if n.maxData!=0{if r.MaxData==nil{r.MaxData=map[string]int{}};r.MaxData[id]=n.maxData}\n\t\tif n.groups != 0')
rep('return (2*m+b2i(slices.Contains(rec.Whole, id)))*(protMaxParity+1) + rec.Groups[id]','return ((2*m+b2i(slices.Contains(rec.Whole,id)))*(protMaxParity+1)+rec.Groups[id])*(protMaxData+1)+rec.MaxData[id]')
rep('Groups   int    `json:"groups,omitempty"`\n\tSurvives','Groups   int    `json:"groups,omitempty"`\n MaxData int `json:"max_data,omitempty"`\n\tSurvives')
rep('Groups: c.Groups, Metadata: meta}', 'Groups:c.Groups,MaxData:c.MaxData,Metadata:meta}')
rep('g := protGeom{k: cfg.classGroupDataLimit(n.m, n.groups), m: n.m}', 'k:=cfg.classGroupDataLimit(n.m,n.groups)\n if n.maxData>0{k=min(k,n.maxData)}\n g:=protGeom{k:k,m:n.m}')
rep('rs.Survives = protClassPromise(cfg, need)','rs.Survives = protClassPromise(cfg, need)\n if need.maxData>0 {rs.Survives+=fmt.Sprintf("; at most %d data columns per protected pack",need.maxData)}')
rep('version 4, or 5 for explicit group promises','version 4, 5 for explicit group promises, or 6 for explicit repair width')
(p/'candidate.go.part').write_text(s)
