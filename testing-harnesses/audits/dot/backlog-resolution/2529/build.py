import pathlib,hashlib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2527-src/zeros3.go')
assert hashlib.sha256(base.read_bytes()).hexdigest()=='9279d8ac80986e230bdd9cd6b05fe268fcee5f62a9318abeff4c0dbc8a7b539a';s=base.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('if c.FormatVersion == protClassVersion {\n\t\treturn c.Base\n\t}', 'if c.FormatVersion==protClassVersion||c.FormatVersion==protGroupClassVersion{return c.Base}')
rep('c.FormatVersion > protClassVersion || c.mode()', 'c.FormatVersion > protGroupClassVersion || c.mode()')
rep('if (c.FormatVersion == protClassVersion) != (len(c.Classes) > 0) {\n\t\treturn errors.New("protect: version 4 is a configuration with classes, and only it has them")\n\t}', '''if (c.FormatVersion==protClassVersion||c.FormatVersion==protGroupClassVersion)!=(len(c.Classes)>0) {
 return errors.New("protect: versions 4 and 5 are configurations with classes, and only they have them")
 }
 if len(c.Classes)>0 && c.FormatVersion!=protClassVersionFor(c.Classes){return errors.New("protect: group-class configuration version disagrees with its classes")}''')
rep('limit = c.classDataLimit(n.m)\n\t}', 'limit = c.classGroupDataLimit(n.m,n.groups)\n }')
rep('c.Base, c.FormatVersion, c.Classes = c.FormatVersion, protClassVersion, old.Classes','c.Base, c.FormatVersion, c.Classes = c.FormatVersion, protClassVersionFor(old.Classes), old.Classes')
rep('protNeed{m, slices.Contains(rec.Whole, id)}','protNeed{m:m,whole:slices.Contains(rec.Whole,id),groups:rec.Groups[id]}')
rep('if g.valid() && need.meets(g, cfg.local()) && ps.complete(g, p, cfg.local()) {','if g.valid() && need.meets(g,cfg.local()) && ps.complete(g,p,cfg.local()) && (need.groups==0 || ps.spread(ps.columns(g,p),p)>=need.groups) {')
rep('whole := flags.Bool("whole", false, "class: beside the store, k <= m: the parity alone gives each of its packs back")','''whole := flags.Bool("whole", false, "class: beside the store, k <= m: the parity alone gives each of its packs back")
 groupLoss:=flags.Int("groups",0,"class: minimum declared failure groups any loss of which its packs must survive (domains only)")''')
rep('protClass{Root: *classRoot, M: max(0, *m), Whole: *whole}','protClass{Root:*classRoot,M:max(0,*m),Whole:*whole,Groups:*groupLoss}')
rep('flags.Parse(args[1:])\n\tif *root == "" || flags.NArg() != 0 {\n\t\tlog.Fatal("zeros3: protect requires -store")','flags.Parse(args[1:])\n if *groupLoss!=0&&args[0]!="class" {log.Fatal("zeros3: -groups belongs to protect class")}\n if *root == "" || flags.NArg() != 0 {\n log.Fatal("zeros3: protect requires -store")')
rep('// PROTECT.json with classes is version 4 (base_version keeps what it was): older builds refuse it rather than retiring the','// PROTECT.json with classes is version 4, or 5 for explicit group promises (base_version keeps what it was): older builds refuse it rather than retiring the')
rep('protClassVersion = 4','protClassVersion = 4\n protGroupClassVersion=5 // older builds must refuse explicit group promises')
rep('Whole bool   `json:"whole,omitempty"`\n}', 'Whole bool   `json:"whole,omitempty"`\n Groups int `json:"groups,omitempty"` // minimum guaranteed declared group losses\n}')
rep('type protNeed struct {\n\tm     int\n\twhole bool\n}', 'type protNeed struct {\n m int\n whole bool\n groups int\n}')
rep('func (n protNeed) join(o protNeed) protNeed { return protNeed{max(n.m, o.m), n.whole || o.whole} }','func (n protNeed) join(o protNeed) protNeed {return protNeed{m:max(n.m,o.m),whole:n.whole||o.whole,groups:max(n.groups,o.groups)}}')
rep('protNeed{cl.M, cl.Whole}','protNeed{m:cl.M,whole:cl.Whole,groups:cl.Groups}')
rep('func (c *protectConfig) validateClasses() error {','''func protClassVersionFor(classes []protClass) int {
 for _,cl:=range classes {if cl.Groups!=0{return protGroupClassVersion}}
 return protClassVersion
}
// Bound by the ordinary safe maximum, then enforce the stronger explicit
// group promise before any storage-optimal geometry is selected.
func(c *protectConfig) classGroupDataLimit(m,groups int)int{
 k:=c.classDataLimit(m)
 if groups>0 {
  for k>0 && c.tolerates(protGeom{k:k,m:m})<groups {k--}
 }
 return k
}

func (c *protectConfig) validateClasses() error {''')
rep('case cl.Whole && (cl.M < 1 || !c.local()):','''case cl.Groups<0 || cl.Groups>cl.M || cl.Groups>0&&c.local():
 return fmt.Errorf("protect: %s: explicit group losses must be 0..m and are only for domains",cl.Root)
 case cl.Whole && (cl.M < 1 || !c.local()):''')
rep('case !c.local() && cl.M > 0 && c.classDataLimit(cl.M) < 1:', 'case !c.local() && cl.M>0 && c.classGroupDataLimit(cl.M,cl.Groups)<1:')
rep('return fmt.Errorf("protect: %s: no geometry can survive the loss of one declared group with %d parity columns", cl.Root, cl.M)','return fmt.Errorf("protect: %s: no geometry can survive the loss of %d declared group(s) with %d parity columns",cl.Root,max(1,cl.Groups),cl.M)')
rep('switch {\n\tcase len(c.Classes) > 0 && c.FormatVersion != protClassVersion:\n\t\tc.Base, c.FormatVersion = c.FormatVersion, protClassVersion\n\tcase len(c.Classes) == 0 && c.FormatVersion == protClassVersion:\n\t\tc.FormatVersion, c.Base = c.Base, 0\n\t}', '''if len(c.Classes)>0 {
  if c.FormatVersion!=protClassVersion&&c.FormatVersion!=protGroupClassVersion{c.Base=c.FormatVersion}
  c.FormatVersion=protClassVersionFor(c.Classes)
 }else if c.FormatVersion==protClassVersion||c.FormatVersion==protGroupClassVersion{c.FormatVersion,c.Base=c.Base,0}''')
rep('needOf[i] = protNeed{c.M, c.Whole}','needOf[i]=protNeed{m:c.M,whole:c.Whole,groups:c.Groups}')
rep('Whole    []string       `json:"whole,omitempty"` // packs whose parity must give them back alone','Whole    []string       `json:"whole,omitempty"` // packs whose parity must give them back alone\n Groups map[string]int `json:"groups,omitempty"` // explicit declared group-loss promises')
rep('r.Packs[id] = n.m\n\t\tif n.whole {','r.Packs[id]=n.m\n if n.groups!=0{if r.Groups==nil{r.Groups=map[string]int{}};r.Groups[id]=n.groups}\n if n.whole {')
rep('return 2*m + b2i(slices.Contains(rec.Whole, id))','return (2*m+b2i(slices.Contains(rec.Whole,id)))*(protMaxParity+1)+rec.Groups[id]')
rep('Whole    bool   `json:"whole,omitempty"`\n\tSurvives string','Whole    bool   `json:"whole,omitempty"`\n Groups int `json:"groups,omitempty"`\n Survives string')
rep('need := protNeed{c.M, c.Whole}','need:=protNeed{m:c.M,whole:c.Whole,groups:c.Groups}')
rep('rs := ProtectRootState{Root: c.Root, M: c.M, Whole: c.Whole, Metadata: meta}','rs:=ProtectRootState{Root:c.Root,M:c.M,Whole:c.Whole,Groups:c.Groups,Metadata:meta}')
rep('if !cfg.local() && ps.spread(ps.columns(g, p), p) < cfg.tolerates(g) {','if !cfg.local() && ps.spread(ps.columns(g,p),p)<max(cfg.tolerates(g),need.groups) {')
rep('g := protGeom{k: cfg.classDataLimit(n.m), m: n.m}','g:=protGeom{k:cfg.classGroupDataLimit(n.m,n.groups),m:n.m}')
(p/'candidate.go.part').write_text(s)
